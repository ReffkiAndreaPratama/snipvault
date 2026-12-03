.PHONY: build install run test
build: ; go build .
install: ; go install .
run: ; go run . list
test: ; go test ./...
