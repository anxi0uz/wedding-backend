package handler

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	TokenID string    `json:"token_id"`
	jwt.RegisteredClaims
}
