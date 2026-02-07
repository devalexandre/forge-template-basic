.PHONY: dev build migrate-up migrate-down tailwind tailwind-build docker-up docker-down clean

# Development with hot reload (docker)
dev:
	docker compose -f docker-compose.dev.yml up --build

# Development local (requires postgres running)
dev-local:
	@command -v air > /dev/null 2>&1 || go install github.com/air-verse/air@v1.61.7
	air -c .air.toml

# Build production docker image
build:
	docker compose build

# Run production
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

# Migrations
migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-source file://migrations \
		-database "$${DATABASE_URL}" up

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-source file://migrations \
		-database "$${DATABASE_URL}" down 1

migrate-create:
	@read -p "Migration name: " name; \
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		create -ext sql -dir migrations -seq $$name

# Tailwind CSS
tailwind:
	npx tailwindcss --config web/tailwind.config.js -i web/static/css/input.css -o web/static/css/output.css --watch

tailwind-build:
	npx tailwindcss --config web/tailwind.config.js -i web/static/css/input.css -o web/static/css/output.css --minify

# Clean
clean:
	rm -rf tmp/
	docker compose -f docker-compose.dev.yml down -v
