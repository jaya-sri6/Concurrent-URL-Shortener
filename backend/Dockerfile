FROM golang:1.21-alpine AS builder
RUN apk add --no-cache git gcc musl-dev
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /url-shortener ./cmd/api

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /url-shortener /usr/local/bin/url-shortener
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/url-shortener"]
