.PHONY: openapi

openapi:
	@go test -v -run TestGenerateOpenAPI ./test
