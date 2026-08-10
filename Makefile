BINARY := ctrl
ifeq ($(OS),Windows_NT)
BINARY := ctrl.exe
endif

.PHONY: all build test lint fmt check tidy clean

all: check

build:
	go build -o $(BINARY) .

test:
	go test ./...

lint:
	go vet ./...
	@if gofmt -l . | grep -q .; then \
		echo "Unformatted files:"; gofmt -l .; exit 1; \
	else \
		echo "gofmt: clean"; \
	fi

fmt:
	gofmt -w .

tidy:
	go mod tidy

check: lint build test

clean:
	rm -f $(BINARY)
