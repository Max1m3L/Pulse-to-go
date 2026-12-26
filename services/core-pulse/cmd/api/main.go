package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/handler"
	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/repository"
	"github.com/Max1m3L/pulse-to-go/services/core-pulse/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	dbUrl := "postgres://pulse_user:pulse_password@localhost:5432/pulse_db?sslmode=disable"

	pool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		slog.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		slog.Error("cannot ping postgres", "err", err)
		os.Exit(1)
	}
	slog.Info("Connected to Postgres")

	pulseRepo := repository.NewPostgresPulseRepo(pool)
	pulseService := service.NewPulseService(pulseRepo)
	pulseHandler := handler.NewPulseHandler(pulseService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /pulses", pulseHandler.CreatePulse)

	slog.Info("starting core-pulse server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("server error", "err", err)
		os.Exit(1)
	}

}
