include .env

DATABASE_URL := $(DB_USERNAME):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_DATABASE)

.PHONY: serve build test migration migrate migrate-rollback migrate-status

server:
	go run .

build:
	go build -o go-todo .

test:
	go test ./...

migration:
	migrate create -ext sql -dir db/migrations -seq$(name)

migrate:
	migrate -path migrations -database "mysql://$(DATABASE_URL)" up

migrate-rollback:
	migrate -path migrations -database "mysql://$(DATABASE_URL)" down 1

migrate-status:
	migrate -path migrations -database "mysql://$(DATABASE_URL)" version