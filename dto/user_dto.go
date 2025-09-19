package dto

import "time"

type UpdateProfileRequest struct {
	Name         string  `json:"name" validate:"required"`
	IndustryType string  `json:"industryType" validate:"required"`
	Role         string  `json:"role" validate:"required"`
	Country      string  `json:"country" validate:"required"`
	About        *string `json:"about"`
	Image        *string `json:"image"`
}

type UserResponse struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	Email               string      `json:"email"`
	IndustryType        string      `json:"industryType"`
	Role                string      `json:"role"`
	Country             string      `json:"country"`
	About               *string     `json:"about,omitempty"`
	Image               *string     `json:"image,omitempty"`
	OnboardingCompleted bool        `json:"onboardingCompleted"`
    CreatedAt           time.Time   `json:"createdAt"`
    UpdatedAt           time.Time   `json:"updatedAt"`
}

