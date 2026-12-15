default:
	make build
	make dry-run

build:
	mkdir -p bin
	go build -o bin/selfish .

test:
	go vet ./...
	go test -cover ./...

dry-run: 
	go run . --client fake _examples/*

compare:
	./scripts/compare-cli.sh

verify-gom:
	./scripts/verify-gom.sh

.PHONY: dry-run default build test compare verify-gom
