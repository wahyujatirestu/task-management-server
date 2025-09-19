package model

import "time"	

type Workspace struct {
	ID          string    `db:"id"`
	Name        string    `db:"name"`
	Description *string   `db:"description"`
	OwnerID     string    `db:"ownerId"`
	InviteCode  string    `db:"inviteCode"`
	CreatedAt   time.Time `db:"createdAt"`
	UpdatedAt   time.Time `db:"updatedAt"`
}