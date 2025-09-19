package dto

import "time"

type ActivityResponse struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	ProjectID   string    `json:"projectId"`
	UserID      string    `json:"userId"`
	CreatedAt   time.Time `json:"createdAt"`
}