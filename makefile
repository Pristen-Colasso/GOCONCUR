### File 2: `Makefile` (NEW)

```makefile
.PHONY: build test test-race bench clean install dashboard dashboard-dev serve fmt vet check version

# Build the CLI binary
build:
	go build -o bin/goconcur ./cmd/goconcur

# Install to GOPATH/bin
install:
	go install ./cmd/goconcur

# Run all tests
test:
	go test ./...

# Run tests with race detector
test-race:
	go test -race ./...

# Run performance benchmarks
bench:
	go test -bench=. -benchmem ./...

# Run integration tests
test-integration:
	go test -v ./tests/...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf web/dashboard/.next
	rm -rf web/dashboard/node_modules

# Build the web dashboard
dashboard:
	cd web/dashboard && npm install && npm run build

# Run the dashboard in dev mode
dashboard-dev:
	cd web/dashboard && npm run dev

# Start the API server
serve: build
	./bin/goconcur serve

# Format code
fmt:
	go fmt ./...
	cd web/dashboard && npm run lint -- --fix

# Vet code
vet:
	go vet ./...

# Run all quality checks
check: fmt vet test-race

# Display version
version:
	@go run ./cmd/goconcur version
```