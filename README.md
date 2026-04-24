# CodeSentinel 🛡️

A CLI-based AI security scanner agent built in Go that uses the CodeAct paradigm to detect secrets, misconfigurations, and common vulnerabilities in source code.

## What it does

CodeSentinel combines static pattern analysis with an AI-powered CodeAct loop to scan codebases for security issues. 

It operates in two modes:

- **Scan mode** — static pattern analysis + AI-powered risk assessment. Supports both plain string matching and regex patterns. Safe, no code execution.
- **Agent mode** — full CodeAct loop where the LLM generates and executes bash code to investigate and remediate issues.

## How CodeAct works

1. User provides a task via CLI
2. Agent sends the task to an LLM (Anthropic Claude)
3. LLM generates a bash snippet to accomplish it
4. Agent executes the snippet and captures the output
5. Output is fed back to the LLM as context
6. Loop repeats up to N iterations or until the task is complete

The separation between scan and agent mode is intentional — security analysis should never execute arbitrary code. Agent mode exists for deeper investigation tasks like tracing when a secret was introduced in git history, or verifying a fix was applied correctly.

## Requirements

- Go 1.21+
- Anthropic API key

## Build

```bash
go build -o codesentinel .
```

## Run

### Scan mode
```bash
./codesentinel scan <path/to/scan>
```

### Agent mode
```bash
./codesentinel agent "<task>"
```

## Examples

```bash
# Scan a directory for secrets and misconfigurations
./codesentinel scan ./src

# Use the agent to investigate a specific issue
./codesentinel agent "Check if any .env files were accidentally committed in git history"
```

## Configuration

Set the following environment variables before running:

| Variable | Required | Default | Description |
|---|---|---|---|
| `ANTHROPIC_API_KEY` | ✅ | — | Your Anthropic API key |
| `CODESENTINEL_ANTHROPIC_MODEL` | ✅ | — | Model ID (e.g. `claude-haiku-4-5-20251001`) |
| `CODESENTINEL_ANTHROPIC_MAX_TOKENS` | ❌ | 1024 | Max tokens per request |
| `CODESENTINEL_ANTHROPIC_TIMEOUT` | ❌ | 30 | API timeout in seconds |
| `CODESENTINEL_MAX_LLM_ITERATIONS` | ❌ | 5 | Max CodeAct loop iterations |
| `CODESENTINEL_PROMPT_TEMPLATE_PATH` | ❌ | prompts/security_analyst_template.txt | Path to prompt template file |
| `CODESENTINEL_RULES_PATH` | ❌ | rules.json | Path to rules config file |

## Customization

### Scan rules

Edit `rules.json` to add or modify detection patterns:

```json
[
  {"name": "API Key", "is_regex": false, "pattern": "api_key"},
  {"name": "Password", "is_regex": false, "pattern": "password"},
  {"name": "Secret", "is_regex": false, "pattern": "secret"},
  {"name": "Token", "is_regex": false, "pattern": "token"},
  {"name": "Private Key", "is_regex": false, "pattern": "private_key"},
  {"name": "Eval Usage", "is_regex": false, "pattern": "eval("},
  {"name": "Exec Usage", "is_regex": false, "pattern": "exec("},
  {
    "name": "Secret Assignment",
    "is_regex": true,
    "pattern": "(?i)(api_key|password|secret|token)\\s*[:=]\\s*[\"'][^\"']{4,}[\"']"
  }
]
```

Set `is_regex: true` to use the pattern as a regular expression instead of a plain string match.

### Prompt template

Edit `prompts/security_analyst_template.txt` to customize how the AI analyzes findings. The template is loaded at runtime — no recompilation needed.

## Project structure