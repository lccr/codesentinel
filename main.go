package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func main(){
	modelID := os.Getenv("CODESENTINEL_MODEL")
	if len(os.Args) > 2 {
		modelID = os.Args[2]
	}
	if modelID == "" {
		fmt.Println("Error: model not set. Use CODESENTINEL_MODEL env var or pass it as argument.")
		os.Exit(1)
	}
	var maxTokens int64 = 1024
	maxTokensEnv := os.Getenv("CODESENTINEL_MAX_TOKENS")
	if maxTokensEnv != "" {		
		parsed, err := strconv.ParseInt(maxTokensEnv, 10, 64)
		if err != nil {
			fmt.Println("Error: invalid max tokens value.")
			os.Exit(1)
		}
		maxTokens = parsed
	}	

	if len(os.Args) < 2 {
		fmt.Println("Error: prompt required as first argument.")
		os.Exit(1)
	}
	prompt := os.Args[1]
	if prompt == "" {
		fmt.Println("Error: prompt not set. Pass it as the first argument.")
		os.Exit(1)
	}

	client := anthropic.NewClient(
		option.WithAPIKey(os.Getenv("ANTHROPIC_API_KEY")),
	)
	resp, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		MaxTokens: maxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
		Model: anthropic.ModelClaudeSonnet4_6,
	})

	if err != nil {
		fmt.Println("Error calling Anthropic API:", err)
		os.Exit(1)
	}
	fmt.Println(resp.Content[0].Text)
}

