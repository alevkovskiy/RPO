FROM golang:1.26-alpine AS builder

WORKDIR /src

ARG GOOSE_VERSION=v3.27.0

RUN apk add --no-cache build-base sqlite-dev git

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN GOBIN=/out go install github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}
RUN CGO_ENABLED=1 GOOS=linux go build -o /out/lab2 ./cmd/server

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache nginx sqlite-libs openssl ca-certificates

ENV APP_PORT=8080
ENV DB_PATH=/app/storage/app.db

COPY --from=builder /out/lab2 /app/lab2
COPY --from=builder /out/goose /usr/local/bin/goose
COPY migrations /app/migrations
COPY deploy /app/deploy
RUN chmod +x /app/deploy/entrypoint.sh

EXPOSE 8888

ENTRYPOINT ["/app/deploy/entrypoint.sh"]
