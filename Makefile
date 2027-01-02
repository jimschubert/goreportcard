.PHONY: all check fix fmt fmt-check build install lint test snapshot-cli start public

all: check

check: fix fmt-check lint build test

GRC_DATABASE_PATH ?= ./db

GOLANGCI_LINT_VERSION ?= v2.15.0

fix:
	go fix ./...

fmt:
	golangci-lint fmt ./...

fmt-check:
	@diff="$$(golangci-lint fmt --diff ./...)" || exit $$?; \
	if [ -n "$$diff" ]; then printf '%s\n' "$$diff"; exit 1; fi

build:
	go build ./...

# Installs the tools pinned in the go.mod "tool" block.
install:
	go install tool

# golangci-lint runs gofmt (formatter), govet, staticcheck, misspell, and the rest of .golangci.yml.
lint:
	@[ -x "$(shell which golangci-lint)" ] || go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	golangci-lint run ./...

test:
	 go test -cover ./...

snapshot-cli:
	goreleaser build --clean --snapshot --id goreportcard-cli --single-target

public:
	mkdir -p public/assets/font-awesome/css public/assets/font-awesome/fonts
	cp internal/assets/bulma.0.0.23.min.css public/assets/
	cp internal/assets/goreportcard.css public/assets/
	cp internal/assets/biggopher.png public/assets/
	cp internal/assets/favicon.ico public/assets/
	cp internal/assets/font-awesome/css/font-awesome.min.css public/assets/font-awesome/css/
	cp internal/assets/font-awesome/fonts/* public/assets/font-awesome/fonts/

start:
	@mkdir -p "$(GRC_DATABASE_PATH)" || { \
		echo "Could not create Badger database directory: $(GRC_DATABASE_PATH)"; \
		echo "Set GRC_DATABASE_PATH to a writable directory, for example:"; \
		echo "  GRC_DATABASE_PATH=$$HOME/.local/share/goreportcard make start"; \
		exit 1; \
	}
	@test -w "$(GRC_DATABASE_PATH)" || { \
		echo "Badger database directory is not writable: $(GRC_DATABASE_PATH)"; \
		echo "Set GRC_DATABASE_PATH to a writable directory, for example:"; \
		echo "  GRC_DATABASE_PATH=$$HOME/.local/share/goreportcard make start"; \
		exit 1; \
	}
	GRC_DATABASE_PATH="$(GRC_DATABASE_PATH)" go run ./cmd/goreportcard
