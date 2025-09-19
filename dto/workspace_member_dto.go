package dto

import "time"

type AddWorkspaceMemberRequest struct {
	UserID      string `json:"userId" validate:"required"`
	WorkspaceID string `json:"workspaceId" validate:"required"`
	AccessLevel string `json:"accessLevel"`
}

type WorkspaceMemberResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	WorkspaceID string    `json:"workspaceId"`
	AccessLevel string    `json:"accessLevel"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}