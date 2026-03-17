package keys

import (
	"time"
)

type UserProviderKey struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Provider     string    `json:"provider"`
	KeyEncrypted string    `json:"key_encrypted"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AddKeyRequest struct {
	UserID   string `json:"user_id" binding:"omitempty"`
	Provider string `json:"provider" binding:"required"`
	APIKey   string `json:"api_key" binding:"required"`
}

type GetKeyRequest struct {
	UserID   string `form:"user_id" binding:"omitempty"`
	Provider string `form:"provider" binding:"omitempty"`
}
