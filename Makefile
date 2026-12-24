.PHONY: up down migrate-up

up:
	docker compose up -d

down:
	docker compose down

migrate-up:
	docker exec -i pulse_postgres psql -U pulse_user -d pulse_db < migrations/001_init_schema.up.sql
