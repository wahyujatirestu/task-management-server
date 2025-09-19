package model

import "time"

type Comment struct {
	ID        string    `db:"id"`
	Content   string    `db:"content"`
	ProjectID string    `db:"projectId"`
	UserID    string    `db:"userId"`
	CreatedAt time.Time `db:"createdAt"`
	UpdatedAt time.Time `db:"updatedAt"`
}