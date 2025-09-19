package model

import "time"

type Task struct {
	ID        string    `db:"id"`
	Title     string    `db:"title"`
	Status    string    `db:"status"`
	Priority  string    `db:"priority"`
	StartDate time.Time `db:"startDate"`
	DueDate   time.Time `db:"dueDate"`
	Position  int       `db:"position"`
	ProjectID string    `db:"projectId"`
	Assignee  *string   `db:"assigneeId"`
	CreatedAt time.Time `db:"createdAt"`
	UpdatedAt time.Time `db:"updatedAt"`
}