package model

import "time"

type Activity struct {
	ID          string    `db:"id"`
	Type        string    `db:"type"`
	Description string    `db:"description"`
	ProjectID   string    `db:"projectId"`
	UserID      string    `db:"userId"`
	CreatedAt   time.Time `db:"createdAt"`
}