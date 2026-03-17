package api

import (
	"github.com/gin-gonic/gin"

	"github.com/example/ai-gateway/internal/auth"
	"github.com/example/ai-gateway/internal/keys"
	"github.com/example/ai-gateway/internal/providers"
)

type RouterDeps struct {
	Resolver        providers.ModelResolver
	KeyStore        keys.UserKeyStore
	ProviderFactory *providers.ProviderFactory
	AuthHandler     *AuthHandler
	KeyHandler      *KeyHandler
	JWTSecret       string
}

func NewRouter(deps RouterDeps) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	v1 := router.Group("/v1")

	v1.POST("/auth/register", deps.AuthHandler.Register)
	v1.POST("/auth/login", deps.AuthHandler.Login)

	protected := v1.Group("")
	protected.Use(auth.AuthMiddleware(deps.JWTSecret))
	chatHandler := NewChatHandler(deps.Resolver, deps.KeyStore, deps.ProviderFactory)
	protected.POST("/chat/completions", chatHandler.PostChatCompletions)
	protected.POST("/keys", deps.KeyHandler.Create)
	protected.GET("/keys", deps.KeyHandler.GetApiKey)
	protected.GET("/keys", deps.KeyHandler.ListKeys)
	protected.GET("/keys", deps.KeyHandler.DeleteKey)

	return router
}
