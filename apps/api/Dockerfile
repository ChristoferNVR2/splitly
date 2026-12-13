FROM golang:1.27.4 AS builder

WORKDIR /app

ENV CGO_ENABLED=0

COPY go.mod go.sum ./

RUN go mod download

RUN go build -o /goose github.com/pressly/goose/v3/cmd/goose

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN go build -o /api ./cmd/api


FROM alpine:3.23 AS base

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

USER app


FROM base AS migrate

COPY --from=builder /goose /usr/local/bin/goose

COPY migrations/*.sql ./migrations/

ENTRYPOINT ["goose"]


FROM base AS api

COPY --from=builder /api /usr/local/bin/api

EXPOSE 8080

ENTRYPOINT ["api"]
