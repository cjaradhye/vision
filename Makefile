.PHONY: fmt vet build test check

fmt:
	gofmt -w .

vet:
	go vet ./...

build:
	go build -o ./bin/vision ./cmd/vision

test:
	go test ./...

check:
	@echo "gofmt:" && test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	$(MAKE) vet
	$(MAKE) build
	$(MAKE) test
