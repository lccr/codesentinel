package main

import (
	"strings"
)

type ScanRule struct {
	Name 	  string
	Pattern   string
}

var rules = []ScanRule{
    { Name: "API Key", Pattern: "api_key" },
    { Name: "Password", Pattern: "password" },
    { Name: "Secret", Pattern: "secret" },
    { Name: "Token", Pattern: "token" },
    { Name: "Private Key", Pattern: "private_key" },
}

type Finding struct {
	RuleName string
	Line     int
	Content  string
}


func scanForSecrets(code string) []Finding {
	lines := strings.Split(code, "\n")
	findings := []Finding{}

	// simple and basic scanning logic: check if any line contains any of the patterns defined in the rules
	for i, line := range lines {
		for _, rule := range rules {
			if strings.Contains(strings.ToLower(line), strings.ToLower(rule.Pattern)) {
				findings = append(findings, Finding{
					RuleName: rule.Name,
					Line: i+1,
					Content: line,
				})
			}
		}
	}
	return findings
}