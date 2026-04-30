.PHONY: build run-relay run-agent run-api docker-up docker-down clean

build:
	go build -o bin/relay ./cmd/relay
	go build -o bin/agent ./cmd/agent
	go build -o bin/api ./cmd/api

run-relay: build
	./bin/relay

run-agent: build
	./bin/agent

run-api: build
	./bin/api

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

clean:
	rm -rf bin/
