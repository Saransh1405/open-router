package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/ai-gateway/internal/auth"
	"github.com/example/ai-gateway/internal/keys"
	"github.com/example/ai-gateway/internal/providers"
)

// ChatHandler handles chat completion HTTP requests.
// Flow: authenticate user → resolve model to provider → get user's API key for that provider → call provider → return response.
type ChatHandler struct {
	resolver   providers.ModelResolver
	keyStore   keys.UserKeyStore
	providerFactory *providers.ProviderFactory
}

// NewChatHandler creates a new ChatHandler with the given resolver, key store, and provider factory.
func NewChatHandler(resolver providers.ModelResolver, keyStore keys.UserKeyStore, providerFactory *providers.ProviderFactory) *ChatHandler {
	return &ChatHandler{
		resolver:        resolver,
		keyStore:       keyStore,
		providerFactory: providerFactory,
	}
}

// PostChatCompletions handles POST /v1/chat/completions.
// 1. Get user from context (set by auth middleware after sign-in/token validation).
// 2. Resolve request model to provider name (e.g. gpt-4o-mini → openai).
// 3. Get user's API key for that provider (from key store; later DB).
// 4. Call provider and return OpenAI-compatible response.
func (h *ChatHandler) PostChatCompletions(c *gin.Context) {
	var req providers.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "messages are required"})
		return
	}

	// If model not specified, resolver will use default (e.g. gpt-4o-mini).
	if req.Model == "" {
		req.Model = providers.DefaultModel
	}

	// 1. User identity from auth middleware (later: real user ID from JWT/session).
	userID := c.Request.Context().Value(auth.UserIDContextKey)
	userIDStr, _ := userID.(string)
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not identified"})
		return
	}

	// 2. Resolve model → provider (e.g. gpt-4o-mini → openai).
	providerName, ok := h.resolver.ProviderForModel(req.Model)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported model: " + req.Model})
		return
	}

	ctx := c.Request.Context()

	// 3. Get user's API key for this provider (later: from DB after user uploads keys).
	apiKey, err := h.keyStore.GetAPIKey(ctx, userIDStr, providerName)
	if err != nil {
		var notFound keys.ErrKeyNotFound
		if errors.As(err, &notFound) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "please add your API key for " + providerName + " in settings",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 4. Build provider and call completion.
	provider, err := h.providerFactory.GetProvider(providerName, apiKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp, err := provider.ChatCompletion(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
