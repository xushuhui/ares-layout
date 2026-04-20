package test

import (
	"testing"
)

func TestGenerateOpenAPI(t *testing.T) {
	err := GenerateOpenAPI("../internal/server", "../api", "../openapi.yaml")
	if err != nil {
		t.Fatalf("generate openapi failed: %v", err)
	}
}
