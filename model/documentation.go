package model

import "time"

type Documentation struct {
	ID        string    `db:"id"`
	ProjectID string    `db:"projectId"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"createdAt"`
	UpdatedAt time.Time `db:"updatedAt"`
	UpdatedBy *string   `db:"updatedBy"`
}