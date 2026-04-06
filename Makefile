GO_PACKAGES := $(shell go list ./... | grep -v '/frontend/node_modules/')

run:
	go run main.go

lint:
	golangci-lint run --timeout 10m $(GO_PACKAGES)

test:
	go test -v -coverprofile=cover.out $(GO_PACKAGES)
	go tool cover -func=cover.out

frontend-install:
	cd frontend && npm ci

frontend-lint:
	cd frontend && npm run lint

frontend-build:
	cd frontend && npm run build
