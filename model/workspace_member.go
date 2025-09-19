package model

import "time"


type WorkspaceMember struct {
	ID          string      `db:"id"`
	UserID      string      `db:"userId"`
	WorkspaceID string      `db:"workspaceId"`
	AccessLevel string      `db:"accessLevel"`
	CreatedAt   time.Time   `db:"createdAt"`
	UpdatedAt   time.Time   `db:"updatedAt"`
}