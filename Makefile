.PHONY: test vet fmt check

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(git ls-files '*.go')

check: fmt test vet
