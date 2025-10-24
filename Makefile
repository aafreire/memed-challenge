include ./.env
export

.PHONY: up
up:
	docker compose -f docker-compose-dev.yml up -d

.PHONY: down
down:
	docker compose -f docker-compose-dev.yml down

.PHONY: logs
logs:
	docker compose -f docker-compose-dev.yml logs -f

.PHONY: migrate
migrate:
	docker compose -f docker-compose-dev.yml --profile tools run --rm migrations

.PHONY: migrate-down
migrate-down:
	docker compose -f docker-compose-dev.yml --profile tools run --rm migrations sh -c 'migrate -path /migrations -database "$$DATABASE_URL" down 1'

.PHONY: clean
clean:
	docker compose -f docker-compose-dev.yml down -v

.PHONY: test-setup
test-setup:
	@echo "Creating test database..."
	@docker exec memed-challenge-db psql -U postgres -c "CREATE DATABASE memed_test;" 2>/dev/null || echo "Database memed_test already exists"
	@echo "Running migrations on test database..."
	@docker compose -f docker-compose-dev.yml --profile tools run --rm -e DATABASE_URL=postgres://postgres:postgres@postgres:5432/memed_test?sslmode=disable migrations

.PHONY: test
test: test-setup
	docker compose -f docker-compose-dev.yml --profile tools run --rm tests

.PHONY: lint
lint:
	docker compose -f docker-compose-dev.yml --profile tools run --rm lint
