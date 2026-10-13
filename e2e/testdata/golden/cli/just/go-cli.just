build-bin:
    go build -o demo ./cmd/demo

run *args:
    go run ./cmd/demo {{args}}

release-check:
    goreleaser check
