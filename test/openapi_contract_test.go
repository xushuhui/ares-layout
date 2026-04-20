package test

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestOpenAPIRefsExist(t *testing.T) {
	const outputFile = "../openapi.yaml"
	err := GenerateOpenAPI("../internal/server", "../api", outputFile)
	if err != nil {
		t.Fatalf("generate openapi failed: %v", err)
	}

	spec, err := loadOpenAPISpec(outputFile)
	if err != nil {
		t.Fatalf("load openapi failed: %v", err)
	}

	missingRefs := make([]string, 0)
	for path, item := range spec.Paths {
		missingRefs = appendMissingSchemaRefs(missingRefs, spec, path, "get", item.Get)
		missingRefs = appendMissingSchemaRefs(missingRefs, spec, path, "post", item.Post)
		missingRefs = appendMissingSchemaRefs(missingRefs, spec, path, "put", item.Put)
		missingRefs = appendMissingSchemaRefs(missingRefs, spec, path, "delete", item.Delete)
	}

	if len(missingRefs) > 0 {
		t.Fatalf("found undefined schema refs:\n%s", strings.Join(missingRefs, "\n"))
	}
}

func TestOpenAPIPathsUseAPIPrefix(t *testing.T) {
	const outputFile = "../openapi.yaml"
	err := GenerateOpenAPI("../internal/server", "../api", outputFile)
	if err != nil {
		t.Fatalf("generate openapi failed: %v", err)
	}

	spec, err := loadOpenAPISpec(outputFile)
	if err != nil {
		t.Fatalf("load openapi failed: %v", err)
	}

	for path := range spec.Paths {
		if !strings.HasPrefix(path, "/api/") {
			t.Fatalf("path %q should start with /api/", path)
		}
	}
}

func appendMissingSchemaRefs(missingRefs []string, spec OpenAPI, path, method string, op *Operation) []string {
	if op == nil {
		return missingRefs
	}

	for _, response := range op.Responses {
		for _, media := range response.Content {
			missingRefs = appendMissingSchemaRef(missingRefs, spec, path, method, media.Schema.Ref)
		}
	}

	if op.RequestBody != nil {
		for _, media := range op.RequestBody.Content {
			missingRefs = appendMissingSchemaRef(missingRefs, spec, path, method, media.Schema.Ref)
		}
	}

	return missingRefs
}

func appendMissingSchemaRef(missingRefs []string, spec OpenAPI, path, method, ref string) []string {
	const prefix = "#/components/schemas/"
	if !strings.HasPrefix(ref, prefix) {
		return missingRefs
	}

	schemaName := strings.TrimPrefix(ref, prefix)
	if _, ok := spec.Components.Schemas[schemaName]; ok {
		return missingRefs
	}

	return append(missingRefs, method+" "+path+" -> "+ref)
}

func loadOpenAPISpec(path string) (OpenAPI, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return OpenAPI{}, err
	}

	var spec OpenAPI
	err = yaml.Unmarshal(raw, &spec)
	if err != nil {
		return OpenAPI{}, err
	}
	return spec, nil
}
