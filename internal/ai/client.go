package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

// Client is the interface every AI backend must implement.
type Client interface {
	Complete(ctx context.Context, req AIRequest) (*AIResponse, error)
}

// ProviderFactory creates a Client for a given apiKey and baseURL.
// If baseURL is empty the factory should fall back to its default endpoint.
type ProviderFactory func(apiKey, baseURL string) Client

// providerRegistry maps provider names to their factories; guarded by registryMu.
var (
	registryMu       sync.RWMutex
	providerRegistry = map[Provider]ProviderFactory{}
)

// RegisterProvider adds or replaces the factory for the given provider name.
// Safe to call concurrently. Use in init() to plug in custom backends.
func RegisterProvider(name Provider, factory ProviderFactory) {
	registryMu.Lock()
	defer registryMu.Unlock()
	providerRegistry[name] = factory
}

// ListProviders returns the names of all registered providers.
func ListProviders() []Provider {
	registryMu.RLock()
	defer registryMu.RUnlock()
	names := make([]Provider, 0, len(providerRegistry))
	for k := range providerRegistry {
		names = append(names, k)
	}
	return names
}

// init pre-registers all built-in providers. OpenAI-compatible providers share
// the same wire format; only the base URL and default model differ.
func init() {
	registerOpenAICompatible(ProviderOpenAI, "https://api.openai.com", "gpt-4o")
	registerOpenAICompatible(ProviderGroq, "https://api.groq.com/openai", "llama-3.3-70b-versatile")
	registerOpenAICompatible(ProviderMistral, "https://api.mistral.ai", "mistral-large-latest")
	registerOpenAICompatible(ProviderTogether, "https://api.together.xyz", "meta-llama/Llama-3-70b-chat-hf")
	registerOpenAICompatible(ProviderPerplexity, "https://api.perplexity.ai", "llama-3.1-sonar-large-128k-online")
	registerOpenAICompatible(ProviderDeepSeek, "https://api.deepseek.com", "deepseek-chat")
	registerOpenAICompatible(ProviderOpenRouter, "https://openrouter.ai/api", "openai/gpt-4o")

	// Ollama uses its own native /api/chat endpoint.
	RegisterProvider(ProviderOllama, func(_, baseURL string) Client {
		if baseURL == "" {
			baseURL = "http://localhost:11434"
		}
		return &OllamaClient{baseURL: baseURL, httpClient: &http.Client{}}
	})
}

// registerOpenAICompatible is a convenience helper for OpenAI-compatible providers.
func registerOpenAICompatible(name Provider, defaultBaseURL, defaultModel string) {
	RegisterProvider(name, func(apiKey, baseURL string) Client {
		if baseURL == "" {
			baseURL = defaultBaseURL
		}
		return NewOpenAICompatibleClient(apiKey, baseURL, defaultModel)
	})
}



// NewAIClient creates a Client for the given provider. All parameters can be
// overridden via env vars: KUBESAGE_AI_PROVIDER, KUBESAGE_AI_API_KEY,
// KUBESAGE_AI_BASE_URL. Use RegisterProvider to add custom backends.
func NewAIClient(provider Provider, apiKey string, baseURL string) (Client, error) {
	if p := os.Getenv("KUBESAGE_AI_PROVIDER"); p != "" {
		provider = Provider(p)
	}
	if k := os.Getenv("KUBESAGE_AI_API_KEY"); k != "" {
		apiKey = k
	}
	if u := os.Getenv("KUBESAGE_AI_BASE_URL"); u != "" {
		baseURL = u
	}
	if provider == "" {
		provider = ProviderOpenAI
	}

	registryMu.RLock()
	factory, ok := providerRegistry[provider]
	registryMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf(
			"unknown AI provider %q — registered providers: %v\n"+
				"call ai.RegisterProvider() to add a custom backend",
			provider, ListProviders(),
		)
	}

	return factory(apiKey, baseURL), nil
}

// OpenAICompatibleClient implements Client for any provider that speaks the
// OpenAI /v1/chat/completions wire format.
type OpenAICompatibleClient struct {
	apiKey       string
	baseURL      string
	defaultModel string
	httpClient   *http.Client
}

// NewOpenAICompatibleClient constructs an OpenAICompatibleClient with the given credentials.
func NewOpenAICompatibleClient(apiKey, baseURL, defaultModel string) *OpenAICompatibleClient {
	return &OpenAICompatibleClient{
		apiKey:       apiKey,
		baseURL:      baseURL,
		defaultModel: defaultModel,
		httpClient:   &http.Client{},
	}
}

type openAIRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *OpenAICompatibleClient) Complete(ctx context.Context, req AIRequest) (*AIResponse, error) {
	model := req.Model
	if model == "" {
		if m := os.Getenv("KUBESAGE_AI_MODEL"); m != "" {
			model = m
		} else {
			model = c.defaultModel
		}
	}

	messages := []openAIMessage{}
	if req.SystemPrompt != "" {
		messages = append(messages, openAIMessage{Role: "system", Content: req.SystemPrompt})
	}
	messages = append(messages, openAIMessage{Role: "user", Content: req.UserPrompt})

	body, err := json.Marshal(openAIRequest{Model: model, Messages: messages})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var oaiResp openAIResponse
	if err := json.Unmarshal(respBytes, &oaiResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if oaiResp.Error != nil {
		return nil, fmt.Errorf("provider error: %s", oaiResp.Error.Message)
	}
	if len(oaiResp.Choices) == 0 {
		return nil, fmt.Errorf("provider returned no choices")
	}

	return &AIResponse{
		Content: oaiResp.Choices[0].Message.Content,
		Model:   oaiResp.Model,
		Usage: TokenUsage{
			PromptTokens:     oaiResp.Usage.PromptTokens,
			CompletionTokens: oaiResp.Usage.CompletionTokens,
		},
	}, nil
}

// OllamaClient calls a locally running Ollama instance using its native API.
type OllamaClient struct {
	baseURL    string
	httpClient *http.Client
}

type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type ollamaResponse struct {
	Model   string        `json:"model"`
	Message openAIMessage `json:"message"`
	Error   string        `json:"error,omitempty"`
}

func (c *OllamaClient) Complete(ctx context.Context, req AIRequest) (*AIResponse, error) {
	model := req.Model
	if model == "" {
		if m := os.Getenv("KUBESAGE_AI_MODEL"); m != "" {
			model = m
		} else {
			model = "llama3"
		}
	}

	messages := []openAIMessage{}
	if req.SystemPrompt != "" {
		messages = append(messages, openAIMessage{Role: "system", Content: req.SystemPrompt})
	}
	messages = append(messages, openAIMessage{Role: "user", Content: req.UserPrompt})

	body, err := json.Marshal(ollamaRequest{Model: model, Messages: messages, Stream: false})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var olResp ollamaResponse
	if err := json.Unmarshal(respBytes, &olResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if olResp.Error != "" {
		return nil, fmt.Errorf("ollama error: %s", olResp.Error)
	}

	return &AIResponse{
		Content: olResp.Message.Content,
		Model:   olResp.Model,
	}, nil
}
