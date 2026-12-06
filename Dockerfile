FROM golang:1.26-bookworm AS builder

# Install build dependencies
RUN apt-get update && apt-get install -y git gcc libc6-dev ca-certificates

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate swagger docs
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.6


# Generate swagger (after frontend assets are in place, though swag doesn't strictly depend on them but main.go might embed them)
RUN swag init -g cmd/dashboard/main.go -o cmd/dashboard/docs --parseDependency || true

# Build the application
RUN CGO_ENABLED=1 go build -v -ldflags="-s -w" -o dashboard ./cmd/dashboard

# Final stage
FROM debian:bookworm-slim

LABEL org.opencontainers.image.title="nezha"
LABEL org.opencontainers.image.description="Self-hosted, lightweight server and website monitoring and O&M tool"
LABEL org.opencontainers.image.url="https://github.com/Shannon-x/nezha"
LABEL org.opencontainers.image.source="https://github.com/Shannon-x/nezha"
LABEL org.opencontainers.image.licenses="WTFPL"

RUN apt-get update && apt-get install -y ca-certificates tzdata && rm -rf /var/lib/apt/lists/*

WORKDIR /dashboard

COPY --from=builder /app/dashboard ./app
COPY script/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

VOLUME ["/dashboard/data"]
EXPOSE 8008
ARG TZ=Asia/Shanghai
ENV TZ=$TZ

ENTRYPOINT ["/entrypoint.sh"]
