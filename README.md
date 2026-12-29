# Pulse to go

Real-time radar of spontaneous local activities built with Go, PostgreSQL, Redis GEO, RabbitMQ, and WebSockets.

---

## System Architecture

![System Architecture](docs/architecture.png)

---

## Quick Start

1. Start infrastructure (PostgreSQL, Redis, RabbitMQ):
   ```bash
   make up

2. Apply database schema:
    ```bash
   make migrate-up

3. Run the Core:
    ```bash
   cd services/core-pulse && go run cmd/api/main.go
   
---
