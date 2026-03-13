package ai

// Provider identifies which AI backend to use.
// Well-known providers are pre-registered. Use RegisterProvider to add your own.
type Provider string

const (
	// OpenAI-compatible providers (all use the /v1/chat/completions wire format).
	ProviderOpenAI     Provider = "openai"
	ProviderGroq       Provider = "groq"
	ProviderMistral    Provider = "mistral"
	ProviderTogether   Provider = "together"
	ProviderPerplexity Provider = "perplexity"
	ProviderDeepSeek   Provider = "deepseek"
	ProviderOpenRouter Provider = "openrouter"

	// ProviderOllama uses Ollama's native /api/chat endpoint.
	ProviderOllama Provider = "ollama"
)

// AIRequest is the input to an AI completion call.
type AIRequest struct {
	SystemPrompt string
	UserPrompt   string
	// Model overrides the provider's default model for this request.
	Model string
}

// AIResponse is the output of an AI completion call.
type AIResponse struct {
	Content string
	Model   string
	Usage   TokenUsage
}

// TokenUsage records how many tokens were consumed.
type TokenUsage struct {
	PromptTokens     int
	CompletionTokens int
}
