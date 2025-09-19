package dto

import "time"

type CreateWorkspaceRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description *string `json:"description"`
}

type WorkspaceResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	OwnerID     *string   `json:"ownerId"`
	InviteCode  string    `json:"inviteCode"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}