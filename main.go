package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"encoding/json"
)
func main() {
    if len(os.Args) < 3 {
        fmt.Println("Usage:")
        fmt.Println("  go run . scan <path/to/scan>")
        fmt.Println("  go run . agent <task>")
        os.Exit(1)
    }

    mode := os.Args[1]
    input := os.Args[2]

    switch mode {
    case "scan":
        runScanMode(input)
    case "agent":
        agentResult, err := runCodeActLoop(input)
		if err != nil {
			fmt.Printf("Error running agent task: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Agent result:\n%s\n", agentResult)
    default:
        fmt.Printf("Unknown mode: %s\n", mode)
		os.Exit(1)
    }
}

func runScanMode(pathToScan string){
	files, err := os.ReadDir(pathToScan)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		return
	}
	rules, err := loadRules()
	if err != nil {
		fmt.Printf("Error loading rules: %v\n", err)
		return
	}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		filePath := filepath.Join(pathToScan, file.Name())
		contentBytes, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Printf("Error reading file %s: %v\n", file.Name(), err)
			continue
		}
		content := string(contentBytes)
		findings := ScanForPatterns(content, rules)		
		if len(findings) > 0 {
			prompt := buildPrompt(findings, file.Name())
			analysis, err := runCodeActLoop(prompt)
			if err != nil {
				fmt.Printf("Error analyzing findings for file %s: %v\n", file.Name(), err)
				continue
			}
			fmt.Printf("Analysis for file %s:\n%s\n", file.Name(), analysis)
		}else{
			fmt.Printf("No findings in file: %s\n", file.Name())
		}
		fmt.Println("")
	}	
}

func buildPrompt(findings []Finding, fileName string) string {
	securityAnalystTemplatePath := "prompts/security_analyst_template.txt"
	securityAnalystTemplatePathEnv := os.Getenv("CODESENTINEL_PROMPT_TEMPLATE_PATH")
	if securityAnalystTemplatePathEnv != "" {
		securityAnalystTemplatePath = securityAnalystTemplatePathEnv
	}	
	securityAnalystTemplate := "Analyze the following findings from a code scan and provide a detailed security analysis, including potential risks and recommended mitigations:\n\n"
	_, err := os.Stat(securityAnalystTemplatePath)
	if err == nil {		
		contentBytes, err := os.ReadFile(securityAnalystTemplatePath)
		if err == nil {
			securityAnalystTemplate = string(contentBytes)
		}	
	}
	
	var sbPrompt strings.Builder
	sbPrompt.WriteString(securityAnalystTemplate)
	fmt.Fprintf(&sbPrompt, "Findings in file: %s\n", fileName)	
	for _, finding := range findings {
		fmt.Fprintf(&sbPrompt, "- Line %d: %s\n", finding.Line, finding.Content)
	}	
	return sbPrompt.String()

}

func runCodeActLoop(task string) (string, error) {
	maxIterations := 5
	maxIterationsEnv := os.Getenv("CODESENTINEL_MAX_LLM_ITERATIONS")
	if maxIterationsEnv != "" {
		parsed, err := strconv.Atoi(maxIterationsEnv)
		if err != nil {
			return "", fmt.Errorf("Error: invalid CODESENTINEL_MAX_LLM_ITERATIONS environment value.")
		}
		maxIterations = parsed
	}
	conversation := []anthropic.MessageParam{}
	conversation = append(conversation, anthropic.NewUserMessage(anthropic.NewTextBlock(task)))
    for range maxIterations {
        resp, err := chatWithAnthropic(conversation)
		if err != nil {
			return "", fmt.Errorf("Error chatting with Anthropic: %v", err) 
		}
		conversation = append(conversation, anthropic.NewAssistantMessage(anthropic.NewTextBlock(resp)))
		cmdOutput, err := runCmdFromResp(resp)
		if err != nil {
			return "", fmt.Errorf("Error running command from response: %v", err)
		}
		if cmdOutput != "" {
			conversation = append(conversation, anthropic.NewUserMessage(anthropic.NewTextBlock(cmdOutput)))
		} else {
			return resp, nil
		}
    }
    return "", fmt.Errorf("max iterations reached")
}

func runCmdFromResp(response string) (string, error) {
	hasCode := strings.Contains(response, "```")
	if hasCode {
		parts := strings.Split(response, "```")
		if len(parts) < 3 {
			return "", fmt.Errorf("Error: response contains code block but is not properly formatted.")
		}
		code := parts[1]
		// remove first line (language tag like "bash" or "go")
		if idx := strings.Index(code, "\n"); idx != -1 {
			code = code[idx+1:]
		}
		cmd := exec.Command("bash", "-c", code)
		// error intentionally ignored — command failure is fed back to LLM as context for next iteration
		output, _ := cmd.CombinedOutput()		
		return string(output), nil
	}
	return "", nil
}

func chatWithAnthropic(conversation []anthropic.MessageParam) (string, error) {
	modelID := anthropic.ModelClaudeHaiku4_5_20251001
	modelIDEnv := os.Getenv("CODESENTINEL_ANTHROPIC_MODEL")
	if modelIDEnv != "" {
		modelID = modelIDEnv
	}
	var maxTokens int64 = 1024
	maxTokensEnv := os.Getenv("CODESENTINEL_ANTHROPIC_MAX_TOKENS")
	if maxTokensEnv != "" {
		parsed, err := strconv.ParseInt(maxTokensEnv, 10, 64)
		if err != nil {
			return "", fmt.Errorf("Error: invalid CODESENTINEL_ANTHROPIC_MAX_TOKENS enviroment value.")
		}
		maxTokens = parsed
	}
	client := anthropic.NewClient(
		option.WithAPIKey(os.Getenv("ANTHROPIC_API_KEY")),
	)
	contextTimeOutSecs := 30
	contextTimeOutSecsEnv := os.Getenv("CODESENTINEL_ANTHROPIC_TIMEOUT")
	if contextTimeOutSecsEnv != "" {
		parsed, err := strconv.Atoi(contextTimeOutSecsEnv)
		if err != nil {
			return "", fmt.Errorf("Error: invalid CODESENTINEL_ANTHROPIC_TIMEOUT enviroment value.")
		}
		contextTimeOutSecs = parsed
	}
	timeout := time.Second * time.Duration(contextTimeOutSecs)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		MaxTokens: maxTokens,
		Messages:  conversation,
		Model:     modelID,
	})
	if err != nil {
		return "", fmt.Errorf("Error calling Anthropic API: %v", err)
	}
	return resp.Content[0].Text, nil
}

func loadRules() ([]ScanRule, error) {
	rules := []ScanRule{}
	
	rulesFilePath := "rules.json"
	rulesFilePathEnv := os.Getenv("CODESENTINEL_PROMPT_TEMPLATE_PATH")
	if rulesFilePathEnv != "" {
		rulesFilePath = rulesFilePathEnv
	}
	_, err := os.Stat(rulesFilePath)
	if err != nil {
		return nil, fmt.Errorf("Rules file not found: %v", err)
	}
	contentBytes, err := os.ReadFile(rulesFilePath)
	if err != nil {
		return nil, fmt.Errorf("Error reading rules file: %v", err)
	}
	err = json.Unmarshal(contentBytes, &rules)
	if err != nil {
		return nil, fmt.Errorf("Error parsing rules file: %v", err)
	}
	return rules, nil
}


