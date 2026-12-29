default: fmt lint test generate

build:
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

generate:
	cd tools && go generate ./...

docs: generate

fmt:
	go fmt ./...

test:
	go test -v -cover -timeout=120s ./...

testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...

.PHONY: default build install lint generate docs fmt test testacc
