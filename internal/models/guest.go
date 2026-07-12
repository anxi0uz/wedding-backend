package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	GuestRole = "guest"
	AdminRole = "admin"

	RSVPAttending = "attending"
	RSVPDeclined  = "declined"
	RSVPUnsure    = "unsure"
)

type Guest struct {
	ID          uuid.UUID  `db:"id" fieldtag:"immutable" json:"id"`
	FirstName   string     `db:"first_name" fieldtag:"immutable" json:"first_name"`
	LastName    string     `db:"last_name" fieldtag:"immutable" json:"last_name"`
	Role        string     `db:"role" fieldtag:"immutable" json:"role"`
	RSVPStatus  *string    `db:"rsvp_status" json:"rsvp_status"`
	Allergies   *string    `db:"allergies" json:"allergies"`
	LastLoginAt *time.Time `db:"last_login_at" json:"last_login_at"`
	CreatedAt   time.Time  `db:"created_at" fieldtag:"immutable" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type GuestStats struct {
	Total      int `json:"total"`
	Unanswered int `json:"unanswered"`
	Attending  int `json:"attending"`
	Declined   int `json:"declined"`
	Unsure     int `json:"unsure"`
}
