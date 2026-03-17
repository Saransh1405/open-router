package api

import (
	"net/http"

	"github.com/example/ai-gateway/internal/auth"
	"github.com/example/ai-gateway/internal/keys"
	"github.com/gin-gonic/gin"
)

type KeyHandler struct {
	keyHandler *keys.UserKeyStore
}

func NewKeyHandler(keyHandler *keys.UserKeyStore) *KeyHandler {
	return &KeyHandler{keyHandler: keyHandler}
}

func (k *KeyHandler) Create(c *gin.Context) {
	err := k.keyHandler.AddKey(c)
	if err != nil {
		if err == auth.ErrEmailTaken {
			c.JSON(http.StatusConflict, gin.H{"error": "key already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create key"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "key created"})
}

func (k *KeyHandler) GetApiKey(c *gin.Context) {
	key, err := k.keyHandler.GetAPIKey(c)
	if err != nil {
		if err == auth.ErrEmailTaken {
			c.JSON(http.StatusConflict, gin.H{"error": "no key found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get api key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"api_key": key})
}

func (k *KeyHandler) ListKeys(c *gin.Context) {
	providers, err := k.keyHandler.ListKeys(c)
	if err != nil {
		if err == auth.ErrEmailTaken {
			c.JSON(http.StatusConflict, gin.H{"error": "no keys found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list keys"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"providers": providers})
}

func (k *KeyHandler) DeleteKey(c *gin.Context) {
	err := k.keyHandler.DeleteKey(c)
	if err != nil {
		if err == auth.ErrEmailTaken {
			c.JSON(http.StatusConflict, gin.H{"error": "key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "key deleted"})
}
