package users

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	phone	 string    `json:"-"` // Exclude from JSON responses
	Email     string    `json:"email"`
	Password  string    `json:"-"` // Exclude from JSON responses
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserCreateRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Phone    string `json:"phone" validate:"required,e164"` // E.164 format validation
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type UserUpdateRequest struct {
	Username *string `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	Phone    *string `json:"phone,omitempty" validate:"omitempty,e164"` // E.164 format validation
	Email    *string `json:"email,omitempty" validate:"omitempty,email"`
}

