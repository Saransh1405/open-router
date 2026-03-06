package providers

// DefaultModel is used when the client does not send "model" in the request.
const DefaultModel = "gpt-4o-mini"

// ModelResolver maps a model name from the request to the provider that can serve it.
// Later: load mapping from config/DB, support multiple providers per model.
type ModelResolver interface {
	// ProviderForModel returns the provider name (e.g. "openai", "anthropic") for the given model.
	// If the model is unknown or empty, the second return is false.
	ProviderForModel(model string) (providerName string, ok bool)
}

// StaticResolver resolves model → provider using a fixed map (extensible later via config).
type StaticResolver struct {
	// ModelToProvider maps model name or prefix to provider name.
	ModelToProvider map[string]string
}

// NewStaticResolver returns a resolver that maps known OpenAI model names to "openai".
// Add more entries (or load from config) when you add more providers.
func NewStaticResolver() *StaticResolver {
	return &StaticResolver{
		ModelToProvider: map[string]string{
			"gpt-4o-mini": "openai",
			"gpt-4o":      "openai",
			"gpt-4":       "openai",
			"gpt-3.5-turbo": "openai",
		},
	}
}

// ProviderForModel implements ModelResolver. If model is empty, returns DefaultModel's provider.
// Supports exact match and prefix match (e.g. "gpt-4" matches "gpt-4-1106-preview").
func (r *StaticResolver) ProviderForModel(model string) (providerName string, ok bool) {
	if model == "" {
		model = DefaultModel
	}
	if p, ok := r.ModelToProvider[model]; ok {
		return p, true
	}
	// Prefix match: e.g. gpt-4* -> openai
	for prefix, p := range r.ModelToProvider {
		if len(model) >= len(prefix) && model[:len(prefix)] == prefix {
			return p, true
		}
	}
	return "", false
}
