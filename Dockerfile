# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependencies separately from source code
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a statically linked binary (no libc dependency in final image)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server .

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM scratch

COPY --from=builder /app/server /server

# DATABASE_URL and JWT_SECRET must be provided at runtime
ENV DATABASE_URL=""
ENV JWT_SECRET=""

EXPOSE 8080

ENTRYPOINT ["/server"]
