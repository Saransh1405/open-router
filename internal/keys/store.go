package keys

import "context"

// UserKeyStore returns the API key for a given user and provider.
// Later: implement with DB (user_id, provider, encrypted_key); user uploads keys in settings.
type UserKeyStore interface {
	// GetAPIKey returns the user's API key for the given provider (e.g. "openai", "anthropic").
	// If the user has not added a key for this provider, return ErrKeyNotFound so the handler can respond with a clear error.
	GetAPIKey(ctx context.Context, userID string, providerName string) (string, error)
}

// ErrKeyNotFound is returned when the user has not configured an API key for the requested provider.
type ErrKeyNotFound struct {
	Provider string
}

func (e ErrKeyNotFound) Error() string {
	return "API key not found for provider: " + e.Provider
}
