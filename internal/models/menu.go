package models

import (
	"time"

	"github.com/google/uuid"
)

type MenuItem struct {
	ID          uuid.UUID `db:"id" fieldtag:"immutable" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description *string   `db:"description" json:"description"`
	Position    int       `db:"position" json:"position"`
	CreatedAt   time.Time `db:"created_at" fieldtag:"immutable" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}
