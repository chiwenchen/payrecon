.PHONY: test vet check demo

test:
	go test -race ./...

vet:
	go vet ./...

check: vet test

demo:
	@echo "make demo is added in PR-15"
