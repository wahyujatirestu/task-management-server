package model

import "time"

type Workspace struct {
	ID          string    `db:"id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	OwnerID     string    `db:"ownerId"`
	InviteCode  string    `db:"inviteCode"`
	CreatedAt   time.Time `db:"createdAt"`
	UpdatedAt   time.Time `db:"updatedAt"`
}


// optionally include joined user info for responses
type WorkspaceMemberWithUser struct {
	ID          string    `db:"id"`
	WorkspaceID string    `db:"workspaceId"`
	UserID      string    `db:"userId"`
	AccessLevel string    `db:"accessLevel"`
	CreatedAt   time.Time `db:"createdAt"`
	UpdatedAt   time.Time `db:"updatedAt"`

	// extra from join
	UserName  string `db:"user_name"`
	UserEmail string `db:"user_email"`
}

