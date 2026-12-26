package repository

import (
	"context"
	"fmt"

	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPulseRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresPulseRepo(pool *pgxpool.Pool) *PostgresPulseRepo {
	return &PostgresPulseRepo{pool: pool}
}

func (r *PostgresPulseRepo) Create(ctx context.Context, p domain.Pulse) (domain.Pulse, error) {
	query := `
		INSERT INTO pulses (creator_id, title, description, category, latitude, longitude, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
`
	err := r.pool.QueryRow(ctx, query, p.CreatorID, p.Title, p.Description, p.Category,
		p.Latitude, p.Longitude, p.ExpiresAt).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return domain.Pulse{}, fmt.Errorf("failed to insert pulse: %w", err)
	}
	return p, err
}
