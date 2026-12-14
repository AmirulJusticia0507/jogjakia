FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 jogjakia \
    && adduser -S -D -H -u 10001 -G jogjakia jogjakia \
    && mkdir -p /app/migrations /data/ktp \
    && chown -R 10001:10001 /app /data

WORKDIR /app
COPY --from=build --chown=10001:10001 /out/api ./api
COPY --from=build --chown=10001:10001 /out/migrate ./migrate
COPY --chown=10001:10001 migrations/ ./migrations/

ENV TZ=Asia/Jakarta
ENV KTP_STORAGE_DIR=/data/ktp
USER 10001:10001
EXPOSE 8080
CMD ["./api"]
