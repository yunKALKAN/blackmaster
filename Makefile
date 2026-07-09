# BLACKMASTER ULTRA MASTER XVIII — yerel DevOps parity
# Developer Machine ≈ CI Environment

MODULE := github.com/mucize/mios
BINARY := blackmaster
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GOFLAGS := -trimpath
LDFLAGS := -s -w -X main.Version=$(VERSION)

.PHONY: help test vet cover bom-check bom-fix build build-linux docker-dev docker-prod security clean

help:
	@echo "BLACKMASTER hedefleri:"
	@echo "  make test          - unit test"
	@echo "  make cover         - coverage"
	@echo "  make bom-check     - Go BOM tarama (CI gate)"
	@echo "  make bom-fix      - Go BOM temizle"
	@echo "  make vet           - go vet"
	@echo "  make build         - yerel binary"
	@echo "  make security      - govulncheck"
	@echo "  make docker-dev    - dev image"
	@echo "  make docker-prod   - prod image"

bom-check:
	python3 scripts/check_bom.py || python scripts/check_bom.py

bom-fix:
	python3 scripts/strip_bom.py || python scripts/strip_bom.py

test: bom-check
	go test ./... -count=1 -timeout 10m

vet:
	go vet ./...

cover: bom-check
	go test ./... -count=1 -covermode=atomic -coverprofile=coverage.out
	go tool cover -func=coverage.out

build:
	mkdir -p dist
	CGO_ENABLED=0 go build $(GOFLAGS) -ldflags="$(LDFLAGS)" -o dist/$(BINARY) ./cmd/mios

build-linux:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags="$(LDFLAGS)" \
		-o dist/$(BINARY)-linux-amd64 ./cmd/mios

security:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

docker-dev:
	docker build -f container/Dockerfile.dev -t blackmaster:dev .

docker-prod:
	docker build -f container/Dockerfile --build-arg VERSION=$(VERSION) -t blackmaster:$(VERSION) .

clean:
	rm -rf dist coverage.out
