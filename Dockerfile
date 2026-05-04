FROM golang:1.26.2-trixie AS builder
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go build -o ipaggregator ./cmd/server

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /build/ipaggregator .
COPY --from=builder /build/config.yml.example ./config.yml

EXPOSE 8080
CMD ["/app/ipaggregator", "--config", "/app/config.yml"]