package models

import "time"

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Onboarded    bool      `json:"onboarded"`
	CreatedAt    time.Time `json:"created_at"`
}

// MediaToken authorizes streaming a single song for the rest of a login.
type MediaToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Session is the identity behind an authenticated request. LoginID names the
// refresh chain the session belongs to, which outlives token rotation.
type Session struct {
	User    User
	LoginID string
}
