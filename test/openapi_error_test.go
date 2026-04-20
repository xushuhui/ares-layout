package test

import (
	"path/filepath"
	"testing"
)

func TestGenerateOpenAPIReturnsErrorWhenRouteDirMissing(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "openapi.yaml")

	err := GenerateOpenAPI("../internal/not-exists", "../api", outputFile)
	if err == nil {
		t.Fatalf("expected error when route dir missing")
	}
}

func TestGenerateOpenAPIReturnsErrorWhenAPIDirMissing(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "openapi.yaml")

	err := GenerateOpenAPI("../internal/server", "../api/not-exists", outputFile)
	if err == nil {
		t.Fatalf("expected error when api dir missing")
	}
}
