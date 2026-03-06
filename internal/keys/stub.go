package keys

import (
	"context"
)

// StubStore returns a single API key from config for any user/provider.
// Use this until you implement DB-backed storage of per-user, per-provider API keys.
type StubStore struct {
	OpenAIAPIKey string
}

// NewStubStore creates a stub store that always returns the given OpenAI key for provider "openai".
func NewStubStore(openAIAPIKey string) *StubStore {
	return &StubStore{OpenAIAPIKey: openAIAPIKey}
}

// GetAPIKey implements UserKeyStore. Returns the env OpenAI key for "openai"; other providers return ErrKeyNotFound.
func (s *StubStore) GetAPIKey(ctx context.Context, userID string, providerName string) (string, error) {
	if providerName == "openai" && s.OpenAIAPIKey != "" {
		return s.OpenAIAPIKey, nil
	}
	return "", ErrKeyNotFound{Provider: providerName}
}
