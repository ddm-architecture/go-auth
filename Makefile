.PHONY: build
build:
	go build main.go

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: golint
golint:
	golangci-lint run

.PHONY: gosec
gosec:
	gosec ./...

.PHONY: lint
lint:
	golint ./...

.PHONY: run
run:
	go run cmd/main.go

.PHONY: test
test:
	go test -v ./...

.PHONY: test-race
test-race:
	go test -race ./...

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: upgrade
upgrade:
	go get -u ./...

.PHONY: verify
verify:
	go mod verify

.PHONY: vet
vet:
	go vet ./...
