package test

import (
	"os"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"
)

var (
	cachedSpec    OpenAPI
	cachedSpecErr error
	specOnce      sync.Once
)

func getTestSpec(t *testing.T) OpenAPI {
	t.Helper()
	specOnce.Do(func() {
		const outputFile = "../openapi.yaml"
		if err := GenerateOpenAPI("../internal/server", "../api", outputFile); err != nil {
			cachedSpecErr = err
			return
		}
		cachedSpec, cachedSpecErr = loadOpenAPISpec(outputFile)
	})
	if cachedSpecErr != nil {
		t.Fatalf("setup spec: %v", cachedSpecErr)
	}
	return cachedSpec
}

func TestOpenAPIRefsExist(t *testing.T) {
	spec := getTestSpec(t)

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
	spec := getTestSpec(t)

	for path := range spec.Paths {
		if !strings.HasPrefix(path, "/api/") {
			t.Fatalf("path %q should start with /api/", path)
		}
	}
}

func TestOpenAPIPathParamForIDRoutes(t *testing.T) {
	spec := getTestSpec(t)

	pathItem, ok := spec.Paths["/api/users/{id}"]
	if !ok {
		t.Fatalf("missing path /api/users/{id}")
	}

	assertHasIDPathParam(t, "GET /api/users/{id}", pathItem.Get)
	assertHasIDPathParam(t, "PUT /api/users/{id}", pathItem.Put)
	assertHasIDPathParam(t, "DELETE /api/users/{id}", pathItem.Delete)
}

func assertHasIDPathParam(t *testing.T, opName string, op *Operation) {
	t.Helper()
	if op == nil {
		t.Fatalf("%s operation should exist", opName)
	}

	for _, parameter := range op.Parameters {
		if parameter.Name == "id" && parameter.In == "path" && parameter.Required {
			return
		}
	}

	t.Fatalf("%s should include required path parameter id", opName)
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
