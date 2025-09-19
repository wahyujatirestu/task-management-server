package dto

import "time"

type SubscriptionResponse struct {
	ID                string     `json:"id"`
	UserID            string     `json:"userId"`
	Plan              string     `json:"plan"`
	Status            string     `json:"status"`
	LemonSqueezyID    *string    `json:"lemonsqueezyId,omitempty"`
	OrderID           *string    `json:"orderId,omitempty"`
	CustomerID        *string    `json:"customerId,omitempty"`
	CurrentPeriodEnd  *time.Time `json:"currentPeriodEnd,omitempty"`
	Frequency         string     `json:"frequency"`
	CancelAtPeriodEnd bool       `json:"cancelAtPeriodEnd"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}