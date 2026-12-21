.PHONY: build test vet fmt run clean cover

BIN := bin/bot
PKG := ./cmd/bot/

build:
	go build -o $(BIN) $(PKG)

test:
	go test -p 1 ./internal/... -count=1

cover:
	go test -p 1 ./internal/... -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -1

vet:
	go vet ./...

fmt:
	gofmt -w .

run: build
	./$(BIN)

clean:
	rm -rf bin/ coverage.out
