package providers

import "fmt"

// ProviderFactory builds a Provider for a given provider name and API key.
// Used per request: handler resolves model → provider name, gets user's API key, then gets Provider here.
type ProviderFactory struct {
	// Add constructor dependencies for other providers when you add them (e.g. Anthropic base URL).
}

// NewProviderFactory creates a factory that can build any supported provider.
func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{}
}

// GetProvider returns a Provider for the given provider name, using the given API key.
// The API key is the user's own key for that provider (from your key store).
func (f *ProviderFactory) GetProvider(providerName string, apiKey string) (Provider, error) {
	switch providerName {
	case "openai":
		return NewOpenAIProvider(apiKey), nil
	// case "anthropic":
	// 	return NewAnthropicProvider(apiKey), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", providerName)
	}
}
