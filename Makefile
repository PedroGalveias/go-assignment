DB_URL=postgresql://postgres:postgres@localhost:5432/course_service?sslmode=disable
APP_DB_URL=postgresql://app_user:app_password@localhost:5432/course_service?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

sqlc-gen:
	sqlc generate

run:
	APP_DB_URL="$(APP_DB_URL)" go run ./cmd/api

test:
	go test ./...
