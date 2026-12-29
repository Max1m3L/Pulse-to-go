package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/domain"
	"github.com/redis/go-redis/v9"
)

const activePulsesKey = "active_pulses"

type RedisGeoRepo struct {
	rdb *redis.Client
}

func NewRedisGeoRepo(rdb *redis.Client) *RedisGeoRepo {
	return &RedisGeoRepo{rdb: rdb}
}

func (r RedisGeoRepo) AddPulse(ctx context.Context, p domain.Pulse) error {
	err := r.rdb.GeoAdd(ctx, activePulsesKey, &redis.GeoLocation{
		Name:      p.ID.String(),
		Longitude: p.Longitude, //Always FIRST
		Latitude:  p.Latitude,  //Always SECOND
	}).Err()
	if err != nil {
		return fmt.Errorf("redis geoadd failed: %w", err)
	}

	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal pulse failed: %w", err)
	}

	ttl := time.Until(p.ExpiresAt)
	return r.rdb.Set(ctx, "pulse:"+p.ID.String(), data, ttl).Err()
}

func (r RedisGeoRepo) FindNearby(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Pulse, error) {
	locations, err := r.rdb.GeoSearch(ctx, activePulsesKey, &redis.GeoSearchQuery{
		Longitude:  lon,
		Latitude:   lat,
		Radius:     radiusKm,
		RadiusUnit: "km",
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("redis geosearch failed: %w", err)
	}

	pulses := make([]domain.Pulse, 0, len(locations))
	for _, id := range locations {
		val, err := r.rdb.Get(ctx, "pulse:"+id).Result()
		if errors.Is(err, redis.Nil) {
			// Pulse expired -> clean up dead ID from the GEO index
			r.rdb.ZRem(ctx, activePulsesKey, id)
			continue
		}
		if err != nil {
			continue
		}

		var p domain.Pulse
		if err := json.Unmarshal([]byte(val), &p); err == nil {
			pulses = append(pulses, p)
		}
	}

	return pulses, nil
}
