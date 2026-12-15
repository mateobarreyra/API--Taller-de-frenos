ifneq (,$(wildcard .env))
    include .env
    export
endif

export PATH := $(shell go env GOPATH)/bin:$(PATH)

APP_NAME := taller-frenos-api
DB_USER  ?= postgres
DB_PASS  ?= postgres
DB_HOST  ?= localhost
DB_PORT  ?= 5432
DB_NAME  ?= taller_frenos_db
DB_URL   := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
DEV_URL  := docker://postgres/16/dev?search_path=public

.PHONY: db-schema generate migrate apply lint-db build run test test-e2e clean

db-schema:
	PGPASSWORD=$(DB_PASS) psql -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT) -d $(DB_NAME) -f db/schema/schema.sql

generate:
	@sqlc generate

migrate:
	@test -n "$(name)" || (echo "Uso: make migrate name=nombre_migracion" && exit 1)
	atlas migrate diff "$(name)" --dir "file://db/migrations" --to "file://db/schema/schema.sql" --dev-url "$(DEV_URL)"

apply:
	atlas migrate apply --dir "file://db/migrations" --url "$(DB_URL)"

lint-db:
	atlas migrate lint --dir "file://db/migrations" --dev-url "$(DEV_URL)" --latest 1

build: generate
	@mkdir -p tmp
	@go build -o tmp/$(APP_NAME) ./cmd/api

run:
	@air

test:
	@go test -race -v ./...

test-e2e:
	@hurl --test tests/taller.hurl

clean:
	@rm -rf tmp
