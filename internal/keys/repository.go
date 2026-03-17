package keys

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UserKeyStore struct {
	db *sql.DB
}

const bcryptCost = 12

func NewUserKeyStore(db *sql.DB) *UserKeyStore {
	return &UserKeyStore{db: db}
}

func (s *UserKeyStore) GetAPIKey(ctx *gin.Context) (string, error) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user not identified"})
		return "", fmt.Errorf("user not identified")
	}

	userIDStr, ok := userID.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "userID type assertion failed"})
		return "", fmt.Errorf("userID type assertion failed")
	}

	var req GetKeyRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: user_id and provider required"})
		return "", err
	}

	query := `
		SELECT key_encrypted
		FROM user_provider_keys
		WHERE user_id = $1 AND provider = $2
	`

	args := []any{userIDStr}
	if req.Provider != "" {
		args = append(args, req.Provider)
	}

	var key string
	err := s.db.QueryRowContext(ctx, query, args...).Scan(&key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrKeyNotFound{Provider: req.Provider}
		}
		return "", fmt.Errorf("failed to query api key: %w", err)
	}

	// TODO: Decrypt the key here if using encryption.

	return key, nil
}

func (s *UserKeyStore) AddKey(ctx *gin.Context) error {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user not identified"})
		return fmt.Errorf("user not identified")
	}

	userIDStr, ok := userID.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "userID type assertion failed"})
		return fmt.Errorf("userID type assertion failed")
	}

	var req AddKeyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: user_id, provider, and api_key required"})
		return err
	}

	// TODO: Encrypt the key here if using encryption.

	query := `
		INSERT INTO user_provider_keys (user_id, provider, key_encrypted, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		ON CONFLICT (user_id, provider)
		DO UPDATE SET key_encrypted = EXCLUDED.key_encrypted, updated_at = NOW()
	`
	_, err := s.db.ExecContext(ctx, query, userIDStr, req.Provider, req.APIKey)
	if err != nil {
		return fmt.Errorf("failed to save api key: %w", err)
	}
	return nil
}

func (s *UserKeyStore) DeleteKey(ctx *gin.Context) error {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user not identified"})
		return fmt.Errorf("user not identified")
	}

	userIDStr, ok := userID.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "userID type assertion failed"})
		return fmt.Errorf("userID type assertion failed")
	}

	var req GetKeyRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: user_id and provider required"})
		return err
	}

	query := `
		DELETE FROM user_provider_keys
		WHERE user_id = $1 AND provider = $2
	`

	args := []any{userIDStr}
	if req.Provider != "" {
		args = append(args, req.Provider)
	}

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to delete api key: %w", err)
	}
	return nil
}

func (s *UserKeyStore) ListKeys(ctx *gin.Context) ([]string, error) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user not identified"})
		return nil, fmt.Errorf("user not identified")
	}

	userIDStr, ok := userID.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "userID type assertion failed"})
		return nil, fmt.Errorf("userID type assertion failed")
	}

	var req GetKeyRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: user_id required"})
		return nil, err
	}

	query := `
		SELECT provider
		FROM user_provider_keys
		WHERE user_id = $1
	`

	var providers []string
	rows, err := s.db.QueryContext(ctx, query, userIDStr)
	if err != nil {
		return nil, fmt.Errorf("failed to list api keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var provider string
		if err := rows.Scan(&provider); err != nil {
			return nil, fmt.Errorf("failed to scan provider: %w", err)
		}
		providers = append(providers, provider)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return providers, nil
}

func (s *UserKeyStore) EncryptKey(key string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(key), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt key: %w", err)
	}
	return string(hash), nil
}

type ErrKeyNotFound struct {
	Provider string
}

func (e ErrKeyNotFound) Error() string {
	return "API key not found for provider: " + e.Provider
}
