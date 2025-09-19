package dto

import "time"

type CreateTaskRequest struct {
	Title       string    `json:"title" validate:"required"`
	Description *string   `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	StartDate   time.Time `json:"startDate" validate:"required"`
	DueDate     time.Time `json:"dueDate" validate:"required"`
	Position    int       `json:"position"`
	ProjectID   string    `json:"projectId" validate:"required"`
	AssigneeID  *string   `json:"assigneeId"`
}

type TaskResponse struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   time.Time  `json:"startDate"`
	DueDate     time.Time  `json:"dueDate"`
	Position    int        `json:"position"`
	ProjectID   string     `json:"projectId"`
	AssigneeID  *string    `json:"assigneeId,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}