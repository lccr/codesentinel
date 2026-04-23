package main

import (
    "strings"
    "testing"
)

func TestBuildPrompt(t *testing.T) {
    findings := []Finding{
        {RuleName: "API Key", Line: 4, Content: `api_key = "ABC123"`},
    }
    prompt := buildPrompt(findings, "test.js")
    
    if !strings.Contains(prompt, "test.js") {
        t.Error("prompt should contain filename")
    }
    if !strings.Contains(prompt, "Line 4") {
        t.Error("prompt should contain line number")
    }
}

func TestRunCmdFromResp(t *testing.T) {
    response := "here is the result:\n```bash\necho hello\n```"
    output, err := runCmdFromResp(response)
    if err != nil {
        t.Errorf("unexpected error: %v", err)
    }
    if !strings.Contains(output, "hello") {
        t.Errorf("expected 'hello' in output, got: %s", output)
    }
}

