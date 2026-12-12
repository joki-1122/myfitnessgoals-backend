ARG GO_VERSION="1.26.1"

FROM golang:${GO_VERSION}-alpine AS builder

# Install git and bash
RUN apk add --no-cache git bash

WORKDIR /app

ENV GOPRIVATE=github.com/your-org/*
ENV GOTOOLCHAIN=auto

# Accept GitHub PAT as build arg, default empty (set in CI/CD)
ARG GITHUB_PAT=""
# Configure git to use HTTPS with token for private repos if PAT provided
RUN if [ -n "$GITHUB_PAT" ]; then \
      git config --global url."https://${GITHUB_PAT}@github.com/".insteadOf "https://github.com/"; \
    fi

# Copy go.mod and go.sum first for better caching
COPY go.mod go.sum ./

RUN go mod download

# Copy the rest of the source code
COPY . .

ENV CGO_ENABLED=0

# Build the binary for API server
RUN go build -ldflags="-s -w" -o main ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
