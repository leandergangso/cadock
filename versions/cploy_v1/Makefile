.PHONY: build schema test tidy

build:
	go build -o bin/caddydeploy .

schema:
	go run . schema > deploy.schema.json

test:
	go test ./...

tidy:
	go mod tidy
