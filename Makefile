DB_URL="postgresql://root:root@localhost:5433/management_system_db?sslmode=disable"

# Init the database in Docker
db-up:
	docker compose up -d

# Drop the database
db-down:
	docker compose down

# Run migrations
migrate-up:
	migrate -path sql/migrations -database $(DB_URL) -verbose up

# Delete migrations
migrate-down:
	migrate -path sql/migrations -database $(DB_URL) -verbose down

# Generate Go code
sqlc:
	sqlc generate

.PHONY: db-up db-down migrate-up migrate-down sqlc