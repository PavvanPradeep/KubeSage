# Configuration Guide

KubeSage can be configured via environment variables for AI provider integrations, and a YAML configuration file for operational rules and auto-remediation behavior.

## Environment Variables

The following environment variables control the AI inference capabilities:

* `KUBESAGE_AI_PROVIDER`: Specifies the AI provider backend (default: `openai`). Supported values: `openai`, `ollama`, `groq`, `mistral`, `together`, `perplexity`, `deepseek`, `openrouter`.
* `KUBESAGE_AI_API_KEY`: The API key required to authenticate with the remote AI provider. Must be kept secure and excluded from version control. Not required if using `ollama` locally.
* `KUBESAGE_AI_MODEL`: Overrides the default model for a specified provider (e.g., `gpt-4o` for OpenAI, `llama-3.3-70b-versatile` for Groq).
* `KUBESAGE_AI_BASE_URL`: Overrides the default base URL endpoint. Required for local deployments such as `http://localhost:11434` for Ollama.

## Configuration File

KubeSage supports a `.kubesage.yaml` file located in either the current working directory or the user's home directory.

Example `.kubesage.yaml`:

```yaml
ai:
  provider: openai
  model: gpt-4o

rules:
  disabled:
    - missing-readiness-probe
    - no-latest-tag
  severity_override:
    missing-resource-limits: CRITICAL

remediation:
  auto_approve: false
  max_retries: 3
  cooldown_seconds: 300
```

### Options

* `ai.provider`: AI provider to use.
* `ai.model`: specific model for the AI provider.
* `rules.disabled`: A list of rule names to exclude from static analysis.
* `rules.severity_override`: A key-value mapping to enforce a specific severity level (`LOW`, `MEDIUM`, `HIGH`, `CRITICAL`) for designated rules.
* `remediation.auto_approve`: If `true`, safe remediations are applied automatically without user intervention during debug execution.
* `remediation.max_retries`: The maximum number of auto-remediation attempts permitted per target within an hour window.
* `remediation.cooldown_seconds`: The minimum interval required between consecutive apply actions on the same target.
