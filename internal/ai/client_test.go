package ai

import (
	"context"
	"testing"
)

func TestNewAIClient_KnownProviders(t *testing.T) {
	known := []Provider{
		ProviderOpenAI, ProviderGroq, ProviderMistral,
		ProviderTogether, ProviderPerplexity, ProviderDeepSeek,
		ProviderOpenRouter, ProviderOllama,
	}
	for _, p := range known {
		_, err := NewAIClient(p, "test-key", "")
		if err != nil {
			t.Errorf("provider %q: unexpected error: %v", p, err)
		}
	}
}

func TestNewAIClient_UnknownProvider(t *testing.T) {
	_, err := NewAIClient("nonexistent-provider", "", "")
	if err == nil {
		t.Fatal("expected error for unknown provider, got nil")
	}
}

func TestNewAIClient_DefaultsToOpenAI(t *testing.T) {
	c, err := NewAIClient("", "key", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := c.(*OpenAICompatibleClient); !ok {
		t.Errorf("expected *OpenAICompatibleClient for empty provider, got %T", c)
	}
}

func TestRegisterProvider_CustomBackend(t *testing.T) {
	const customProvider Provider = "test-custom-provider"

	called := false
	RegisterProvider(customProvider, func(apiKey, baseURL string) Client {
		called = true
		return &stubClient{}
	})
	defer func() {
		// Clean up registry after test.
		registryMu.Lock()
		delete(providerRegistry, customProvider)
		registryMu.Unlock()
	}()

	c, err := NewAIClient(customProvider, "k", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("factory was not called")
	}
	if _, ok := c.(*stubClient); !ok {
		t.Errorf("expected *stubClient, got %T", c)
	}
}

func TestRegisterProvider_OverridesExisting(t *testing.T) {
	const overrideProvider Provider = "test-override-provider"
	RegisterProvider(overrideProvider, func(_, _ string) Client { return &stubClient{id: "first"} })
	RegisterProvider(overrideProvider, func(_, _ string) Client { return &stubClient{id: "second"} })
	defer func() {
		registryMu.Lock()
		delete(providerRegistry, overrideProvider)
		registryMu.Unlock()
	}()

	c, _ := NewAIClient(overrideProvider, "", "")
	if s, ok := c.(*stubClient); !ok || s.id != "second" {
		t.Errorf("expected second registration to win, got %v", c)
	}
}

func TestListProviders_ContainsBuiltins(t *testing.T) {
	providers := ListProviders()
	index := map[Provider]bool{}
	for _, p := range providers {
		index[p] = true
	}
	for _, want := range []Provider{ProviderOpenAI, ProviderGroq, ProviderOllama} {
		if !index[want] {
			t.Errorf("ListProviders missing %q", want)
		}
	}
}

func TestNewOpenAICompatibleClient_CustomEndpoint(t *testing.T) {
	c := NewOpenAICompatibleClient("mykey", "https://custom.example.com", "custom-model")
	if c.baseURL != "https://custom.example.com" {
		t.Errorf("unexpected baseURL: %s", c.baseURL)
	}
	if c.defaultModel != "custom-model" {
		t.Errorf("unexpected defaultModel: %s", c.defaultModel)
	}
}

// stubClient is a minimal Client used in registry tests.
type stubClient struct{ id string }

func (s *stubClient) Complete(_ context.Context, _ AIRequest) (*AIResponse, error) {
	return &AIResponse{Content: "stub", Model: s.id}, nil
}
