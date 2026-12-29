package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/domain"
	"github.com/google/uuid"
)

type PulseRepository interface {
	Create(ctx context.Context, p domain.Pulse) (domain.Pulse, error)
}

type GeoRadarRepository interface {
	AddPulse(ctx context.Context, pulse domain.Pulse) error
	FindNearby(ctx context.Context, lat, lon, radiousKm float64) ([]domain.Pulse, error)
}

type PulseService struct {
	repo  PulseRepository
	radar GeoRadarRepository
}

func NewPulseService(repo PulseRepository, radar GeoRadarRepository) *PulseService {
	return &PulseService{repo: repo, radar: radar}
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
	if err := s.radar.AddPulse(ctx, created); err != nil {
		return domain.Pulse{}, fmt.Errorf("failed to index pulse in redis: %w", err)
	}
	if err != nil {
		return domain.Pulse{}, err
	}

	return created, nil
}

func (s *PulseService) GetNearbyPulses(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Pulse, error) {
	if radiusKm <= 0 || radiusKm > 50 {
		radiusKm = 3 // Default 3 km radius
	}
	return s.radar.FindNearby(ctx, lat, lon, radiusKm)
}
