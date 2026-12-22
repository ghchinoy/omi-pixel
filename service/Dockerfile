FROM golang:1.26-alpine AS builder

WORKDIR /app

RUN apk upgrade --no-cache && apk add --no-cache git ca-certificates

COPY go.mod go.sum* ./
RUN go mod download

ARG APP_VERSION=0.5.6

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -v -ldflags="-s -w -X main.Version=${APP_VERSION}" -o /app/server .

FROM alpine:3.24

WORKDIR /app

RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app app

COPY --from=builder --chown=app:app /app/server /app/server

ENV PORT=8080
EXPOSE 8080

USER app

CMD ["/app/server"]
