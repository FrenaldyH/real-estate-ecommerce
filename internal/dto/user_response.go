package dto

import (
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
)

// PublicUserResponse is what anyone may see about a user.
// PhoneNumber is filled for agents only, because it is their business contact.
type PublicUserResponse struct {
	ID          uint           `json:"id"`
	Username    string         `json:"username"`
	FullName    string         `json:"full_name"`
	Role        model.UserRole `json:"role"`
	PhoneNumber string         `json:"phone_number,omitempty"`
}

// UserResponse is the full profile. Send it only to the user it belongs to.
type UserResponse struct {
	ID          uint           `json:"id"`
	NIK         string         `json:"nik"`
	Username    string         `json:"username"`
	FullName    string         `json:"full_name"`
	Email       string         `json:"email"`
	PhoneNumber string         `json:"phone_number"`
	Role        model.UserRole `json:"role"`
	CreatedAt   time.Time      `json:"created_at"`
}

type LoginResponse struct {
	Token string `json:"token"`
}
