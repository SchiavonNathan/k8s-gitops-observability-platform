# Stage 1: Build static Go binary
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /orders-api .

# Stage 2: Minimal distroless runtime image (runs as non-root by default)
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /

COPY --from=builder /orders-api /orders-api

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/orders-api"]
