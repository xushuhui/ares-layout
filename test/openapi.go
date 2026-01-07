package test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type OpenAPI struct {
	OpenAPI    string                `yaml:"openapi"`
	Info       Info                  `yaml:"info"`
	Paths      map[string]PathItem   `yaml:"paths"`
	Components Components            `yaml:"components"`
}

type Info struct {
	Title   string `yaml:"title"`
	Version string `yaml:"version"`
}

type PathItem struct {
	Get    *Operation `yaml:"get,omitempty"`
	Post   *Operation `yaml:"post,omitempty"`
	Put    *Operation `yaml:"put,omitempty"`
	Delete *Operation `yaml:"delete,omitempty"`
}

type Operation struct {
	Summary     string              `yaml:"summary,omitempty"`
	Parameters  []Parameter         `yaml:"parameters,omitempty"`
	RequestBody *RequestBody        `yaml:"requestBody,omitempty"`
	Responses   map[string]Response `yaml:"responses"`
}

type Parameter struct {
	Name     string `yaml:"name"`
	In       string `yaml:"in"`
	Required bool   `yaml:"required"`
	Schema   Schema `yaml:"schema"`
}

type RequestBody struct {
	Required bool                       `yaml:"required"`
	Content  map[string]MediaTypeObject `yaml:"content"`
}

type MediaTypeObject struct {
	Schema SchemaRef `yaml:"schema"`
}

type Response struct {
	Description string                     `yaml:"description"`
	Content     map[string]MediaTypeObject `yaml:"content,omitempty"`
}

type Schema struct {
	Type string `yaml:"type"`
}

type SchemaRef struct {
	Ref string `yaml:"$ref,omitempty"`
}

type Components struct {
	Schemas map[string]SchemaObject `yaml:"schemas"`
}

type SchemaObject struct {
	Type       string                 `yaml:"type"`
	Properties map[string]PropertyDef `yaml:"properties,omitempty"`
}

type PropertyDef struct {
	Type   string     `yaml:"type"`
	Items  *SchemaRef `yaml:"items,omitempty"`
	Format string     `yaml:"format,omitempty"`
}

type Route struct {
	Method  string
	Path    string
	Handler string
	Comment string
}

func GenerateOpenAPI(routeFile, apiDir, outputFile string) {
	routes := parseRoutes(routeFile)
	schemas := parseSchemas(apiDir)

	openapi := OpenAPI{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:   "Ares Layout API",
			Version: "1.0.0",
		},
		Paths:      buildPaths(routes),
		Components: Components{Schemas: schemas},
	}

	data, _ := yaml.Marshal(openapi)
	os.WriteFile(outputFile, data, 0644)
}

func parseRoutes(file string) []Route {
	fset := token.NewFileSet()
	node, _ := parser.ParseFile(fset, file, nil, parser.ParseComments)

	var routes []Route

	for _, decl := range node.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}

		for _, stmt := range fn.Body.List {
			exprStmt, ok := stmt.(*ast.ExprStmt)
			if !ok {
				continue
			}

			call, ok := exprStmt.X.(*ast.CallExpr)
			if !ok {
				continue
			}

			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}

			method := strings.ToUpper(sel.Sel.Name)
			if method != "GET" && method != "POST" && method != "PUT" && method != "DELETE" {
				continue
			}

			if len(call.Args) >= 2 {
				if lit, ok := call.Args[0].(*ast.BasicLit); ok {
					path := strings.Trim(lit.Value, `"`)
					handler := ""
					if sel2, ok := call.Args[1].(*ast.SelectorExpr); ok {
						handler = sel2.Sel.Name
					}

					comment := ""
					for _, cg := range node.Comments {
						if cg.End() < exprStmt.Pos() && fset.Position(cg.End()).Line == fset.Position(exprStmt.Pos()).Line-1 {
							comment = strings.TrimSpace(strings.TrimPrefix(cg.Text(), "//"))
							break
						}
					}

					routes = append(routes, Route{Method: method, Path: path, Handler: handler, Comment: comment})
				}
			}
		}
	}
	return routes
}

func parseSchemas(dir string) map[string]SchemaObject {
	schemas := make(map[string]SchemaObject)

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") {
			return err
		}

		fset := token.NewFileSet()
		node, _ := parser.ParseFile(fset, path, nil, parser.ParseComments)

		ast.Inspect(node, func(n ast.Node) bool {
			typeSpec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}

			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				return true
			}

			props := make(map[string]PropertyDef)
			for _, field := range structType.Fields.List {
				if len(field.Names) == 0 {
					continue
				}

				jsonTag := ""
				if field.Tag != nil {
					tag := strings.Trim(field.Tag.Value, "`")
					for _, part := range strings.Fields(tag) {
						if strings.HasPrefix(part, "json:") {
							jsonTag = strings.Trim(strings.TrimPrefix(part, "json:"), `"`)
							jsonTag = strings.Split(jsonTag, ",")[0]
						}
					}
				}

				if jsonTag == "" || jsonTag == "-" {
					continue
				}

				prop := PropertyDef{}
				switch t := field.Type.(type) {
				case *ast.Ident:
					prop.Type = mapGoType(t.Name)
					if t.Name == "int64" {
						prop.Format = "int64"
					}
				case *ast.ArrayType:
					prop.Type = "array"
					if ident, ok := t.Elt.(*ast.StarExpr); ok {
						if sel, ok := ident.X.(*ast.Ident); ok {
							prop.Items = &SchemaRef{Ref: "#/components/schemas/" + sel.Name}
						}
					}
				}

				props[jsonTag] = prop
			}

			if len(props) > 0 {
				schemas[typeSpec.Name.Name] = SchemaObject{
					Type:       "object",
					Properties: props,
				}
			}
			return true
		})
		return nil
	})

	schemas["ErrorResponse"] = SchemaObject{
		Type: "object",
		Properties: map[string]PropertyDef{
			"code":    {Type: "integer"},
			"message": {Type: "string"},
		},
	}

	return schemas
}

func mapGoType(goType string) string {
	switch goType {
	case "string":
		return "string"
	case "int", "int32", "int64":
		return "integer"
	case "bool":
		return "boolean"
	default:
		return "string"
	}
}

func buildPaths(routes []Route) map[string]PathItem {
	paths := make(map[string]PathItem)

	for _, route := range routes {
		path := strings.ReplaceAll(route.Path, "{id}", "{id}")

		item := paths[path]
		op := buildOperation(route)

		switch route.Method {
		case "GET":
			item.Get = op
		case "POST":
			item.Post = op
		case "PUT":
			item.Put = op
		case "DELETE":
			item.Delete = op
		}

		paths[path] = item
	}

	return paths
}

func buildOperation(route Route) *Operation {
	op := &Operation{
		Summary: route.Comment,
		Responses: map[string]Response{
			"200": {Description: "Success"},
			"400": {Description: "Bad Request", Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/ErrorResponse"}},
			}},
			"500": {Description: "Internal Error", Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/ErrorResponse"}},
			}},
		},
	}

	if route.Comment == "" {
		op.Summary = route.Handler
	}

	if strings.Contains(route.Path, "{id}") {
		op.Parameters = []Parameter{{Name: "id", In: "path", Required: true, Schema: Schema{Type: "integer"}}}
	}

	if route.Method == "POST" && route.Handler == "Create" {
		op.RequestBody = &RequestBody{
			Required: true,
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/CreateUserRequest"}},
			},
		}
		op.Responses["200"] = Response{
			Description: "Success",
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/CreateUserReply"}},
			},
		}
	}

	if route.Method == "PUT" && route.Handler == "Update" {
		op.RequestBody = &RequestBody{
			Required: true,
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/UpdateUserRequest"}},
			},
		}
		op.Responses["200"] = Response{
			Description: "Success",
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/MessageReply"}},
			},
		}
	}

	if route.Method == "GET" && route.Handler == "Get" {
		op.Responses["200"] = Response{
			Description: "Success",
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/UserReply"}},
			},
		}
		op.Responses["404"] = Response{Description: "Not Found", Content: map[string]MediaTypeObject{
			"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/ErrorResponse"}},
		}}
	}

	if route.Method == "GET" && route.Handler == "List" {
		op.Parameters = append(op.Parameters,
			Parameter{Name: "page", In: "query", Required: false, Schema: Schema{Type: "integer"}},
			Parameter{Name: "size", In: "query", Required: false, Schema: Schema{Type: "integer"}},
		)
		op.Responses["200"] = Response{
			Description: "Success",
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/ListUserReply"}},
			},
		}
	}

	if route.Method == "DELETE" && route.Handler == "Delete" {
		op.Responses["200"] = Response{
			Description: "Success",
			Content: map[string]MediaTypeObject{
				"application/json": {Schema: SchemaRef{Ref: "#/components/schemas/MessageReply"}},
			},
		}
	}

	return op
}
