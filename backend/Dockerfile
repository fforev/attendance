# syntax=docker/dockerfile:1

FROM golang:1.27.5 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -tags 'no_mysql no_sqlite3 no_mssql no_clickhouse no_libsql no_vertica no_ydb' \
    -o /bin/goose \
    github.com/pressly/goose/v3/cmd/goose

COPY . .

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -o /bin/api \
    ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /bin/api /api

COPY --from=builder /bin/goose /goose
COPY --from=builder /app/sql/migrations /migrations

EXPOSE 8080

ENTRYPOINT ["/api"]
