conf ?= .env
include $(conf)
export $(shell sed 's/=.*//' $(conf))


.PHONY: build
build: ## Build the container image
	@docker build -t gcr.io/go-expert-483819/desafio-weather-api:v1 .

.PHONY: push
push: ## Push the container image to image registry
	@docker push gcr.io/go-expert-483819/desafio-weather-api:v1

.PHONY: deploy
deploy: ## Deploy to Cloud Run
	@gcloud run deploy desafio-weather-api \
		--image gcr.io/go-expert-483819/desafio-weather-api:v1 \
		--platform managed \
		--region us-central1 \
		--allow-unauthenticated \
		--set-env-vars WEATHERMAP_API_KEY=$(WEATHERMAP_API_KEY)

.PHONY: up
up: ## Put the compose containers up
	@docker-compose up -d --build

.PHONY: down
down: ## Put the compose containers down
	@docker-compose down

## ----- MAIN
.PHONY: serve
serve: ## Run the server
	@go run cmd/app/main.go

.PHONY: test
test: ## Run the tests
	@go test -v ./... -coverprofile=coverage.out
	@go tool cover -html coverage.out -o coverage.html
