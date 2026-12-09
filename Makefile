VERSION ?= dev

.PHONY: test build image run docs

test:
	go vet ./...
	go test ./...

# Regenerate each pack's CONTRACT.md from its pack.yaml.
docs:
	UPDATE_DOCS=1 go test ./internal/docs -run TestContractIsCurrent

build:
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o ld-pack-exporter ./cmd/ld-pack-exporter

image:
	docker build --build-arg VERSION=$(VERSION) -t ld-pack-exporter:$(VERSION) .

# Requires LD_API_TOKEN in the environment.
run: build
	./ld-pack-exporter
