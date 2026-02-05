BINARY_API ?= api
BINARY_GRPC ?= grpc
BINARY_WORKER ?= worker
BINARY_GATEWAY ?= gateway

.PHONY: build
build:
	go build -o bin/$(BINARY_API) ./cmd/api
	go build -o bin/$(BINARY_GRPC) ./cmd/grpc
	go build -o bin/$(BINARY_WORKER) ./cmd/worker
	go build -o bin/$(BINARY_GATEWAY) ./cmd/gateway

.PHONY: generate
generate:
	buf generate api/proto --template tools/buf.gen.yaml

.PHONY: lint-proto
lint-proto:
	./tools/lint-proto.sh

.PHONY: lint
lint:
	./tools/lint.sh

.PHONY: test
test:
	go test ./...

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: dev
dev:
	go run ./cmd/api

.PHONY: dev-api
dev-api:
	go run ./cmd/api

.PHONY: dev-grpc
dev-grpc:
	go run ./cmd/grpc

.PHONY: dev-worker
dev-worker:
	go run ./cmd/worker

.PHONY: dev-gateway
dev-gateway:
	go run ./cmd/gateway

.PHONY: smoke
smoke:
	./tools/smoke.sh
