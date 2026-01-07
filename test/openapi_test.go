package test

import (
	"fmt"
	"testing"
)

func TestGenerateOpenAPI(t *testing.T) {
	GenerateOpenAPI("../internal/server/http.go", "../api", "../openapi.yaml")
	fmt.Println("Generated openapi.yaml")
}
