package user

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type User struct {
	ID           uuid.UUID              `json:"id" db:"id"`
	Username     string                 `json:"username" db:"username" validate:"required,min=3,max=50"`
	Email        string                 `json:"email" db:"email" validate:"required,email"`
	PasswordHash string                 `json:"-" db:"password_hash"`
	AvatarURL    string                 `json:"avatar_url,omitempty" db:"avatar_url"`
	Preferences map[string]interface{} `json:"preferences,omitempty" db:"preferences"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type UpdateUserRequest struct {
	Username  *string                 `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	AvatarURL *string                 `json:"avatar_url,omitempty"`
	Preferences map[string]interface{} `json:"preferences,omitempty"`
}
