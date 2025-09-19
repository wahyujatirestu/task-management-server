package model

import "time"

type User struct {
	ID                  string    `db:"id"`
	Name                *string   `db:"name"`
	Email               string    `db:"email"`
	Username            string    `db:"username"`
	Password            string    `db:"password"`
	About               *string   `db:"about"`
	IndustryType        *string   `db:"industryType"`
	Role                *string   `db:"role"`
	Country             *string   `db:"country"`
	Image               *string   `db:"image"`
	SystemRole          string    `db:"systemRole"`
	OnboardingCompleted bool      `db:"onboardingCompleted"`
	CreatedAt           time.Time `db:"createdAt"`
	UpdatedAt           time.Time `db:"updatedAt"`
}
