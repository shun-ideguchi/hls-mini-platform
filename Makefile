APP_NAME=hls-mini-platform

.PHONY: migrate-up migrate-down migrate-status migrate-redo migrate-reset

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

migrate-redo:
	go run ./cmd/migrate redo

migrate-reset:
	go run ./cmd/migrate reset
