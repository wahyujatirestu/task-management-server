package model

import "time"

type ProjectAccess struct {
	ID                string    `db:"id"`
	WorkspaceMemberID string    `db:"workspaceMemberId"`
	ProjectID         string    `db:"projectId"`
	HasAccess         bool      `db:"hasAccess"`
	CreatedAt         time.Time `db:"createdAt"`
	UpdatedAt         time.Time `db:"updatedAt"`
}