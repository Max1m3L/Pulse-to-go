package service

import (
	"context"
	"time"

	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/domain"
	"github.com/google/uuid"
)

type PulseRepository interface {
	Create(ctx context.Context, p domain.Pulse) (domain.Pulse, error)
}

type PulseService struct {
	repo PulseRepository
}

func NewPulseService(repo PulseRepository) *PulseService {
	return &PulseService{repo: repo}
}

type CreatePulseInput struct {
	CreatorID   uuid.UUID
	Title       string
	Description string
	Category    string
	Latitude    float64
	Longitude   float64
	TTLMinutes  int
}

func (s *PulseService) CreatePulse(ctx context.Context, input CreatePulseInput) (domain.Pulse, error) {
	ttl := input.TTLMinutes
	if ttl <= 0 {
		ttl = 60
	}
	if ttl > 120 {
		ttl = 120
	}

	pulse := domain.Pulse{
		CreatorID:   input.CreatorID,
		Title:       input.Title,
		Description: input.Description,
		Category:    input.Category,
		Latitude:    input.Latitude,
		Longitude:   input.Longitude,
		ExpiresAt:   time.Now().UTC().Add(time.Duration(ttl) * time.Minute),
	}

	created, err := s.repo.Create(ctx, pulse)
	if err != nil {
		return domain.Pulse{}, err
	}

	return created, nil
}
