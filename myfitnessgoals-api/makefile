.DEFAULT_GOAL := test-build

.PHONY: fmt vet test-build

# Format code
fmt:
	go fmt ./...

# Run static analysis
vet:
	go vet ./...

# Test if code can be built (without generating binary)
test-build:
	go build -o /dev/null ./...