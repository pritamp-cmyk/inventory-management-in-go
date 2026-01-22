package model

import "time"

// User represents a user in the system
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"` // ADMIN or USER
	CreatedAt time.Time `json:"created_at,omitempty"`
}
