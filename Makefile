.PHONY: test cover vet fmt

test:
	go test ./...

# Runs the tests with a per-package coverage summary.
cover:
	go test -cover ./...

vet:
	go vet ./...

# Prints files that need formatting; fails if there are any.
fmt:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "$$out"; exit 1; fi
