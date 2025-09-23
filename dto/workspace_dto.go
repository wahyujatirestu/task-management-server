package dto

import "time"

type CreateWorkspaceRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description,omitempty"`
	// OwnerID will be ignored if you pass currentUserID from header; kept for backward compat.
	OwnerID string `json:"ownerId,omitempty"`
}

type UpdateWorkspaceRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type AddMemberRequest struct {
	UserID      string `json:"userId" validate:"required"`
	AccessLevel string `json:"accessLevel" validate:"required,oneof=OWNER MEMBER VIEWER"`
}

type UpdateMemberAccessRequest struct {
	AccessLevel string `json:"accessLevel" validate:"required,oneof=OWNER MEMBER VIEWER"`
}

type UpdateProjectAccessRequest struct {
	ProjectIDs []string `json:"projectIds" validate:"required"`
}

type WorkspaceResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OwnerID     *string   `json:"ownerId,omitempty"`
	InviteCode  string    `json:"inviteCode"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type MemberResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	UserName    string    `json:"userName,omitempty"`
	UserEmail   string    `json:"userEmail,omitempty"`
	AccessLevel string    `json:"accessLevel"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type WorkspaceWithMembersResponse struct {
	Workspace WorkspaceResponse `json:"workspace"`
	Members   []MemberResponse  `json:"members"`
}

type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

type PaginatedWorkspaceResponse struct {
	Data []*WorkspaceResponse `json:"data"`
	Meta PaginationMeta       `json:"meta"`
}
