DOCKER_USER ?= nakhoadocker
TAG ?=
VERSION := $(shell tr -d '[:space:]' < VERSION 2>/dev/null)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null)
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
IMAGE_TAG := $(if $(TAG),$(TAG),latest)
DOCKER_BUILD_VERSION := $(if $(TAG),$(TAG),$(VERSION))
PORT ?= 8080
NODE_IMAGE ?= $(DOCKER_USER)/aenode
TARGET ?=
FORCE ?=

.PHONY: help run test web-build check build build-all release clean docker-build docker-push docker-run docker-stop

help:
	@echo "Danh sách lệnh hỗ trợ:"
	@echo "  make run           - Chạy server Node trực tiếp (foreground)"
	@echo "  make test          - Chạy go vet và go test"
	@echo "  make web-build     - Build frontend web/"
	@echo "  make check         - Kiểm tra đầy đủ Go + Web (vet, test, lint, typecheck, build)"
	@echo "  make build         - Build binary Node (TARGET=os/arch hoặc chọn tương tác)"
	@echo "  make build-all     - Build binary Node cho tất cả kiến trúc"
	@echo "  make release       - Kiểm tra & đẩy release lên GitHub (TAG tùy chọn, mặc định từ VERSION, FORCE=1)"
	@echo "  make clean         - Dọn output trong build/"
	@echo "  make docker-build  - Build Docker image local"
	@echo "  make docker-push   - Build multi-arch (amd64, arm64) & push lên Docker Hub"
	@echo "  make docker-run    - Chạy container Node local (pull từ Hub hoặc build local)"
	@echo "  make docker-stop   - Dừng và xoá container Node local"

run:
	go run ./cmd/server

test:
	go vet ./... && go test ./...

web-build:
	cd web && npm run build

check:
	$(MAKE) test && (cd web && npm run lint && npm run typecheck && npm run build) && go build -o /tmp/aenode-check ./cmd/server && rm -f /tmp/aenode-check

build:
	./build.sh $(TARGET)

build-all:
	./build.sh all

release:
	./release.sh $(TAG) $(if $(filter 1 true yes,$(FORCE)),--force,)

clean:
	rm -f build/aenode-* build/checksums.txt build/.env.example build/env.example

docker-build:
	docker build \
		--build-arg VERSION=$(DOCKER_BUILD_VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(NODE_IMAGE):$(IMAGE_TAG) -f Dockerfile .

docker-push:
	docker buildx build --platform linux/amd64,linux/arm64 \
		--build-arg VERSION=$(DOCKER_BUILD_VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(NODE_IMAGE):$(IMAGE_TAG) \
		$(if $(filter-out latest,$(IMAGE_TAG)),-t $(NODE_IMAGE):latest,) \
		-f Dockerfile . --push

docker-run:
	@docker pull $(NODE_IMAGE):$(IMAGE_TAG) || $(MAKE) docker-build
	@docker rm -f aenode >/dev/null 2>&1 || true
	docker run -d --name aenode \
		-e PORT=$(PORT) \
		-p $(PORT):$(PORT) \
		-p 1883:1883 \
		-p 8883:8883 \
		-v aenode_data:/app/data \
		$(NODE_IMAGE):$(IMAGE_TAG)

docker-stop:
	docker rm -f aenode >/dev/null 2>&1 || true
