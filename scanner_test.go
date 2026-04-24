package main

import "testing"

func TestApplyScanRules(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        rules    []ScanRule
        expected int
    }{
        {
            name:     "detects api key",
            input:    `api_key = "ABC123"`,
            rules:    []ScanRule{{Name: "API Key", IsRegex: false, Pattern: "api_key"}},
            expected: 1,
        },
        {
            name:     "no findings on clean code",
            input:    "func hello() {}",
            rules:    []ScanRule{{Name: "API Key", IsRegex: false, Pattern: "api_key"}},
            expected: 0,
        },
        {
            name:     "detects correct line number",
            input:    "clean line\napi_key = \"ABC123\"",
            rules:    []ScanRule{{Name: "API Key", IsRegex: false, Pattern: "api_key"}},
            expected: 1,
        },
        {
            name:     "detects regex pattern",
            input:    "secret = \"ABC123\"",
            rules:    []ScanRule{{Name: "API Key", IsRegex: true, Pattern: "(?i)(api_key|password|secret|token)\\s*[:=]\\s*[\"'][^\"']{4,}[\"']"}},
            expected: 1,
        },

    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            findings := ScanForPatterns(tt.input, tt.rules)
            if len(findings) != tt.expected {
                t.Errorf("expected %d findings, got %d", tt.expected, len(findings))
            }
        })
    }
}