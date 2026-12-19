.PHONY: test vet fmt run run-web

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l .

run:
	go run ./cmd/smartenergy

run-web:
	go run ./cmd/smartenergy -web
