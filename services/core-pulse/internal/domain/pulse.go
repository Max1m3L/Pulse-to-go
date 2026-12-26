package domain

import (
	"time"

	"github.com/google/uuid"
)

type Pulse struct {
	ID          uuid.UUID
	CreatorID   uuid.UUID
	Title       string
	Description string
	Category    string
	Latitude    float64
	Longitude   float64
	ExpiresAt   time.Time
	CreatedAt   time.Time
}
