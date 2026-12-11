.PHONY: build test run clean docker docker-run install

BINARY=ctxproxy
CMD=./cmd/ctxproxy

build:
	go build -ldflags="-s -w" -o bin/$(BINARY) $(CMD)

test:
	go test ./...

run:
	go run $(CMD)

install:
	go install $(CMD)

clean:
	rm -rf bin/

docker:
	docker build -t ctxproxy:latest .

docker-run:
	docker run --rm -p 8080:8080 \
		-e CTXPROXY_VERBOSE=true \
		ctxproxy:latest
