# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/password-generator \
    ./cmd/password-generator

FROM alpine:3.21

RUN adduser -D -H -u 10001 app
USER app

COPY --from=builder /out/password-generator /usr/local/bin/password-generator

ENTRYPOINT ["password-generator"]
