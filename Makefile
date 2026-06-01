.PHONY: openapi

openapi:
	@go test -v -run TestGenerateOpenAPI ./test

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: fmt
fmt:
	gofumpt -w .

.PHONY: fix
fix:
	go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@latest -fix ./...
