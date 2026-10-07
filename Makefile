.PHONY: build test lint docker run clean

build:
	go build -ldflags="-s -w" -o bin/exporter ./cmd/exporter

test:
	go test ./... -race -coverprofile=cover.out

lint:
	golangci-lint run

docker:
	docker build -t mikrotik-gnmi-exporter:local .

run: build
	./bin/exporter -target=$(TARGET) -user=$(USER) -pass=$(PASS) -insecure

clean:
	rm -rf bin/ cover.out