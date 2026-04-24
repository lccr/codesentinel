package main

import (
	"strings"
	"regexp"
)

type ScanRule struct {
    Name    string `json:"name"`
    IsRegex bool   `json:"is_regex"`
    Pattern string `json:"pattern"`
}

type Finding struct {
	RuleName string
	Line     int
	Content  string
}

func ScanForPatterns(text string, rules []ScanRule) []Finding {
	lines := strings.Split(text, "\n")
	findings := []Finding{}
	for i, line := range lines {
		for _, rule := range rules {
			if rule.IsRegex {
				matched, err := regexp.MatchString(rule.Pattern, line)
				if err != nil {
					continue
				}
				if matched {
					findings = append(findings, Finding{
						RuleName: rule.Name,
						Line: i+1,
						Content: line,
					})
				}
			} else {
				if strings.Contains(strings.ToLower(line), strings.ToLower(rule.Pattern)) {
					findings = append(findings, Finding{
						RuleName: rule.Name,
						Line: i+1,
						Content: line,
					})
				}
			}
		}
	}
	return findings
}