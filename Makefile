VERSION ?= dev

.PHONY: test build image run docs seed

test:
	go vet ./...
	go test ./...

# Regenerate each pack's CONTRACT.md and docs/metric-reference.md from the pack.yaml files.
docs:
	UPDATE_DOCS=1 go test ./internal/docs -run 'TestContractIsCurrent|TestReferenceIsCurrent'

build:
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o ld-pack-exporter ./cmd/ld-pack-exporter

image:
	docker build --build-arg VERSION=$(VERSION) -t ld-pack-exporter:$(VERSION) .

# Requires LD_API_TOKEN in the environment.
run: build
	./ld-pack-exporter

# Send synthetic client-side traffic so a demo account has chargeback data.
# Prints the plan only unless SEND=1. Needs CLIENT_ID (a client-side ID, not a secret).
seed:
	go run ./demo/seed -client-id "$(CLIENT_ID)" $(if $(SEND),-send,)
