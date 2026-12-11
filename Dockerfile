# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /ctxproxy ./cmd/ctxproxy

# Runtime stage
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /ctxproxy /usr/local/bin/ctxproxy
EXPOSE 8080
ENV CTXPROXY_ADDR=:8080
ENTRYPOINT ["ctxproxy"]
