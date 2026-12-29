all: lint build test

GRC_DATABASE_PATH ?= ./db

build:
	go build ./...

install:
	./scripts/make-install.sh

lint: fmt vet staticcheck misspell

fmt:
	./scripts/gofmt.sh

vet:
	go vet ./check ./cmd/... ./download ./handlers ./tools/...
	go vet ./main.go

staticcheck:
	@[ -x "$(shell which staticcheck)" ] || go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
	staticcheck ./...

test:
	 go test -cover ./...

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
	GRC_DATABASE_PATH="$(GRC_DATABASE_PATH)" go run main.go

misspell:
	@[ -x "$(shell which misspell)" ] || go install github.com/client9/misspell/cmd/misspell
	find . -name '*.go' -not -path './_repos/*' -not -path './download/test_downloads/*' -not -path './check/testdata/*' | xargs misspell -error
