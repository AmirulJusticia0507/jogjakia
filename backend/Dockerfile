# Build stage. The module is built with the repository's Go version so the
# resulting binary matches backend/go.mod.
FROM golang:1.23-alpine AS build

WORKDIR /src

# Cache dependencies separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && go build -trimpath -ldflags="-s -w" -o /out/bootstrap-admin ./cmd/bootstrap-admin

# Runtime stage. Runs as a non-root user and keeps writable state in /var.
FROM alpine:3.20

RUN addgroup -S jogjakia && adduser -S -G jogjakia -h /app jogjakia

WORKDIR /app

COPY --from=build /out/api /out/migrate /out/bootstrap-admin /app/
COPY --from=build /src/migrations /app/migrations

# KTP_STORAGE_DIR must point at a persistent, private volume in production.
RUN mkdir -p /var/lib/jogjakia/ktp && chown -R jogjakia:jogjakia /app /var/lib/jogjakia

USER jogjakia

ENV PORT=8080 \
    KTP_STORAGE_DIR=/var/lib/jogjakia/ktp

EXPOSE 8080

# The API serves /healthz for liveness. Readiness (/readyz) also checks the
# database and OIDC discovery, so it is not used here.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1

CMD ["/app/api"]
