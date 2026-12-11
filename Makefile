## Janikoke Arcade — developer tasks
# Requires: Go 1.26+, Node 20+ (for Tailwind), and the templ CLI.

BINARY := bin/arcade
GOBIN  := $(shell go env GOPATH)/bin

.PHONY: help tools deps generate css css-watch build run dev test tidy fmt vet clean docker

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

tools: ## Install the templ CLI
	go install github.com/a-h/templ/cmd/templ@latest

deps: ## Install Node deps (Tailwind) and Go modules
	npm install
	go mod download

generate: ## Generate Go from .templ files
	$(GOBIN)/templ generate

css: ## Build the Tailwind stylesheet (minified)
	npx tailwindcss -i ./static/css/input.css -o ./static/css/app.css --minify

css-watch: ## Rebuild CSS on change
	npx tailwindcss -i ./static/css/input.css -o ./static/css/app.css --watch

build: generate css ## Full build: templ + CSS + Go binary
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BINARY) ./cmd/server

run: build ## Build and run the server
	./$(BINARY)

dev: generate css ## Run with `go run` (regenerates templ + css first)
	go run ./cmd/server

test: generate ## Run the test suite
	go test ./...

tidy: ## Tidy go.mod
	go mod tidy

fmt: ## Format Go and templ sources
	$(GOBIN)/templ fmt .
	go fmt ./...

vet: generate ## Run go vet
	go vet ./...

clean: ## Remove build artefacts
	rm -rf bin
	rm -f static/css/app.css

docker: ## Build the Docker image
	docker build -t janikoke-arcade:latest .
