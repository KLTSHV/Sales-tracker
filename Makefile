APP_PKG=./cmd/api

ifneq (,$(wildcard .env))
	include .env
	export
endif

.PHONY: up down logs psql reset tidy run wait-db

up:
	docker compose up -d
	@echo "Postgres is starting..."

down:
	docker compose down

logs:
	docker compose logs -f db

psql:
	docker compose exec db psql -U $${POSTGRES_USER} -d $${POSTGRES_DB}

reset:
	docker compose down -v

tidy:
	go mod tidy

wait-db:
	@echo "Waiting for Postgres to become healthy..."
	@bash -c ' \
		for i in $$(seq 1 80); do \
			status=$$(docker inspect --format="{{json .State.Health.Status}}" salestracker-db 2>/dev/null | tr -d \"); \
			if [ "$$status" = "healthy" ]; then echo "Postgres is healthy"; exit 0; fi; \
			sleep 1; \
		done; \
		echo "Timeout waiting for Postgres health"; \
		docker compose logs db; \
		exit 1; \
	'

run: up wait-db
	go run $(APP_PKG)