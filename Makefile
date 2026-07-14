BINARY := typing-test
CMD := ./cmd/typing-test

.PHONY: all build run test vet clean

all: build

build:
	go build -o bin/$(BINARY) $(CMD)

run:
	go run $(CMD)

test:
	go test -v ./...

vet:
	go vet ./...

clean:
	rm -rf bin
