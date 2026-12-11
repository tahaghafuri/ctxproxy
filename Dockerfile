# Build stage
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /ctxproxy ./cmd/ctxproxy

# Runtime stage
FROM alpine:3.25
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 -H ctxproxy
COPY --from=builder /ctxproxy /usr/local/bin/ctxproxy
USER ctxproxy
EXPOSE 8080
ENV CTXPROXY_ADDR=:8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/_ctxproxy/health >/dev/null || exit 1
ENTRYPOINT ["ctxproxy"]
