FROM golang:1.21-bookworm AS builder

WORKDIR /app

RUN apt-get update && apt-get install -y \
    clang \
    llvm \
    libbpf-dev \
    linux-headers-amd64 \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go generate ./...
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o network-monitor ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    ca-certificates \
    iproute2 \
    libbpf1 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/network-monitor .

EXPOSE 8080

ENTRYPOINT ["/app/network-monitor"]
CMD ["--mock"]
