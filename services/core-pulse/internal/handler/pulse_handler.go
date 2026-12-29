package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/domain"
	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/service"
	"github.com/google/uuid"
)

type PulseService interface {
	CreatePulse(ctx context.Context, input service.CreatePulseInput) (domain.Pulse, error)
	GetNearbyPulses(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Pulse, error)
}

type PulseHandler struct {
	pulseService PulseService
}

func NewPulseHandler(pulseService PulseService) *PulseHandler {
	return &PulseHandler{pulseService: pulseService}
}

type CreatePulseRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	TTLMinutes  int     `json:"ttl_minutes"`
}

func (h *PulseHandler) CreatePulse(w http.ResponseWriter, r *http.Request) {
	var req CreatePulseRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	if req.Title == "" || req.Category == "" {
		http.Error(w, "title or cateogry can't be empry", http.StatusBadRequest)
		return
	}

	input := service.CreatePulseInput{
		CreatorID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		TTLMinutes:  req.TTLMinutes,
	}

	created, err := h.pulseService.CreatePulse(r.Context(), input)
	if err != nil {
		http.Error(w, "failed to create pulse", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *PulseHandler) GetNearby(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil {
		http.Error(w, "invalid or missing lat", http.StatusBadRequest)
		return
	}

	lon, err := strconv.ParseFloat(q.Get("lon"), 64)
	if err != nil {
		http.Error(w, "invalid or missing lon", http.StatusBadRequest)
		return
	}

	radius, _ := strconv.ParseFloat(q.Get("radius"), 64)

	pulses, err := h.pulseService.GetNearbyPulses(r.Context(), lat, lon, radius)
	if err != nil {
		http.Error(w, "failed to fetch nearby pulses", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pulses)
}
