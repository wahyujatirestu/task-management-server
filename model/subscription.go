package model 

import "time"

type Subscription struct {
	ID                string     `db:"id"`
	UserID            string     `db:"userId"`
	Plan              string     `db:"plan"`
	Status            string     `db:"status"`
	LemonSqueezyID    *string    `db:"lemonsqueezyId"`
	OrderID           *string    `db:"orderId"`
	CustomerID        *string    `db:"customerId"`
	CurrentPeriodEnd  *time.Time `db:"currentPeriodEnd"`
	Frequency         string     `db:"frequency"`
	CancelAtPeriodEnd bool       `db:"cancelAtPeriodEnd"`
	CreatedAt         time.Time  `db:"createdAt"`
	UpdatedAt         time.Time  `db:"updatedAt"`
}