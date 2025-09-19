package dto

import "time"

type ProjectAccessResponse struct {
	ID                string    `json:"id"`
	WorkspaceMemberID string    `json:"workspaceMemberId"`
	ProjectID         string    `json:"projectId"`
	HasAccess         bool      `json:"hasAccess"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}