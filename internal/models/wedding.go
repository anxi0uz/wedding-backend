package models

import (
	"time"

	"github.com/google/uuid"
)

var WeddingSettingsID = uuid.MustParse("00000000-0000-0000-0000-000000000002")

type WeddingSettings struct {
	ID           uuid.UUID  `db:"id" fieldtag:"immutable" json:"id"`
	WeddingAt    *time.Time `db:"wedding_at" json:"wedding_at"`
	VenueName    *string    `db:"venue_name" json:"venue_name"`
	VenueAddress *string    `db:"venue_address" json:"venue_address"`
	Latitude     *float64   `db:"latitude" json:"latitude"`
	Longitude    *float64   `db:"longitude" json:"longitude"`
	MapURL       *string    `db:"map_url" json:"map_url"`
	CreatedAt    time.Time  `db:"created_at" fieldtag:"immutable" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

type ScheduleItem struct {
	ID          uuid.UUID `db:"id" fieldtag:"immutable" json:"id"`
	Title       string    `db:"title" json:"title"`
	Description *string   `db:"description" json:"description"`
	StartTime   string    `db:"start_time" json:"start_time"`
	Position    int       `db:"position" json:"position"`
	CreatedAt   time.Time `db:"created_at" fieldtag:"immutable" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}
