package test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type OpenAPI struct {
	OpenAPI    string              `yaml:"openapi"`
	Info       Info                `yaml:"info"`
	Paths      map[string]PathItem `yaml:"paths"`
	Components Components          `yaml:"components"`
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
	Tags        []string            `yaml:"tags,omitempty"`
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
	Type        string                 `yaml:"type"`
	Description string                 `yaml:"description,omitempty"`
	Properties  map[string]PropertyDef `yaml:"properties,omitempty"`
}

type PropertyDef struct {
	Type        string     `yaml:"type"`
	Description string     `yaml:"description,omitempty"`
	Items       *SchemaRef `yaml:"items,omitempty"`
	Format      string     `yaml:"format,omitempty"`
}

type Route struct {
	Method  string
	Path    string
	Handler string
	Comment string
	Tag     string
}

func GenerateOpenAPI(routeDir, apiDir, outputFile string) error {
	routes, err := parseRoutesFromDir(routeDir)
	if err != nil {
		return fmt.Errorf("parse routes from dir %q: %w", routeDir, err)
	}
	schemas, err := parseSchemas(apiDir)
	if err != nil {
		return fmt.Errorf("parse schemas from dir %q: %w", apiDir, err)
	}

	openapi := OpenAPI{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:   "BBM API",
			Version: "1.0.0",
		},
		Paths:      buildPaths(routes),
		Components: Components{Schemas: schemas},
	}

	data, err := yaml.Marshal(openapi)
	if err != nil {
		return fmt.Errorf("marshal openapi: %w", err)
	}
	err = os.WriteFile(outputFile, data, 0o644)
	if err != nil {
		return fmt.Errorf("write openapi file %q: %w", outputFile, err)
	}
	return nil
}

func parseRoutesFromDir(dir string) ([]Route, error) {
	routes := make([]Route, 0)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		fileRoutes, err := parseRoutes(path)
		if err != nil {
			return err
		}
		routes = append(routes, fileRoutes...)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return routes, nil
}

func parseRoutes(file string) ([]Route, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	routes := make([]Route, 0)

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
					tag := ""
					for _, cg := range node.Comments {
						if cg.End() < exprStmt.Pos() && fset.Position(cg.End()).Line == fset.Position(exprStmt.Pos()).Line-1 {
							text := strings.TrimSpace(strings.TrimPrefix(cg.Text(), "//"))
							// 解析 @tag 标记
							if strings.Contains(text, "@tag") {
								parts := strings.SplitN(text, "@tag", 2)
								comment = strings.TrimSpace(parts[0])
								if len(parts) == 2 {
									tag = strings.TrimSpace(parts[1])
								}
							} else {
								comment = text
							}
							break
						}
					}

					routes = append(routes, Route{Method: method, Path: path, Handler: handler, Comment: comment, Tag: tag})
				}
			}
		}
	}
	return routes, nil
}

func parseSchemas(dir string) (map[string]SchemaObject, error) {
	schemas := make(map[string]SchemaObject)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}

		// 收集所有注释，按行号映射
		commentsByLine := make(map[int]string)
		for _, cg := range node.Comments {
			for _, comment := range cg.List {
				line := fset.Position(comment.Pos()).Line
				commentsByLine[line] = strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			}
		}

		ast.Inspect(node, func(n ast.Node) bool {
			typeSpec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}

			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				return true
			}

			// 获取类型注释（查找类型声明前的注释）
			typeComment := ""

			// 方法1: 尝试从 typeSpec.Doc 获取（标准文档注释）
			if typeSpec.Doc != nil && len(typeSpec.Doc.List) > 0 {
				lastComment := typeSpec.Doc.List[len(typeSpec.Doc.List)-1]
				commentText := strings.TrimSpace(lastComment.Text)

				if strings.Contains(commentText, typeSpec.Name.Name) {
					parts := strings.SplitN(commentText, typeSpec.Name.Name, 2)
					if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
						typeComment = strings.TrimSpace(parts[1])
					}
				} else {
					typeComment = commentText
				}
			} else {
				// 方法2: 手动查找类型定义前最近的注释
				typePos := fset.Position(typeSpec.Pos())
				var bestComment *ast.CommentGroup
				minDistance := 3 // 最多查找前3行

				for _, cg := range node.Comments {
					commentEnd := fset.Position(cg.End())
					distance := typePos.Line - commentEnd.Line

					// 注释必须在类型定义之前，且距离不超过3行
					if distance > 0 && distance <= minDistance {
						// 检查注释内容是否包含类型名
						commentText := cg.Text()
						if strings.Contains(commentText, typeSpec.Name.Name) {
							bestComment = cg
							minDistance = distance
						}
					}
				}

				if bestComment != nil {
					commentText := strings.TrimSpace(bestComment.Text())
					if strings.Contains(commentText, typeSpec.Name.Name) {
						parts := strings.SplitN(commentText, typeSpec.Name.Name, 2)
						if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
							typeComment = strings.TrimSpace(parts[1])
						}
					}
				}
			}

			props := make(map[string]PropertyDef)
			for _, field := range structType.Fields.List {
				if len(field.Names) == 0 {
					continue
				}

				jsonTag := ""
				if field.Tag != nil {
					tag := strings.Trim(field.Tag.Value, "`")
					for part := range strings.FieldsSeq(tag) {
						if after, ok := strings.CutPrefix(part, "json:"); ok {
							jsonTag = strings.Trim(after, `"`)
							jsonTag = strings.Split(jsonTag, ",")[0]
						}
					}
				}

				if jsonTag == "" || jsonTag == "-" {
					continue
				}

				prop := PropertyDef{}

				// 获取字段注释 - 优先使用 field.Comment
				if field.Comment != nil {
					prop.Description = strings.TrimSpace(field.Comment.Text())
				} else {
					// 尝试从行尾注释中获取
					fieldLine := fset.Position(field.End()).Line
					if comment, ok := commentsByLine[fieldLine]; ok {
						prop.Description = comment
					}
				}

				switch t := field.Type.(type) {
				case *ast.Ident:
					prop.Type = mapGoType(t.Name)
					if t.Name == "int64" {
						prop.Format = "int64"
					}
				case *ast.StarExpr: // 指针类型
					// 处理 *RelatedNews 这样的指针类型
					if ident, ok := t.X.(*ast.Ident); ok {
						// 检查是否是基本类型的指针
						if isBasicType(ident.Name) {
							prop.Type = mapGoType(ident.Name)
							if ident.Name == "int64" {
								prop.Format = "int64"
							}
						} else {
							// 对象类型的指针
							prop.Type = "object"
							prop.Items = &SchemaRef{Ref: "#/components/schemas/" + ident.Name}
						}
					}
				case *ast.ArrayType:
					prop.Type = "array"
					// 处理 []string 或 []*RelatedNews
					if ident, ok := t.Elt.(*ast.Ident); ok {
						if ident.Name == "string" {
							// []string - 简单字符串数组
						} else {
							// []OtherType - 对象数组
							prop.Items = &SchemaRef{Ref: "#/components/schemas/" + ident.Name}
						}
					} else if starExpr, ok := t.Elt.(*ast.StarExpr); ok {
						// []*RelatedNews - 指针对象数组
						if ident, ok := starExpr.X.(*ast.Ident); ok {
							prop.Items = &SchemaRef{Ref: "#/components/schemas/" + ident.Name}
						}
					}
				}

				props[jsonTag] = prop
			}

			if len(props) > 0 {
				schemas[typeSpec.Name.Name] = SchemaObject{
					Type:        "object",
					Description: typeComment,
					Properties:  props,
				}
			}
			return true
		})
		return nil
	})

	errorResponseProperties := make(map[string]PropertyDef, 2)
	errorResponseProperties["code"] = PropertyDef{Type: "integer", Description: "错误码"}
	errorResponseProperties["message"] = PropertyDef{Type: "string", Description: "错误信息"}
	schemas["ErrorResponse"] = SchemaObject{
		Type:       "object",
		Properties: errorResponseProperties,
	}

	if err != nil {
		return nil, err
	}

	return schemas, nil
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

func isBasicType(goType string) bool {
	switch goType {
	case "string", "int", "int32", "int64", "bool", "uint", "uint32", "uint64", "float32", "float64":
		return true
	default:
		return false
	}
}

func buildPaths(routes []Route) map[string]PathItem {
	paths := make(map[string]PathItem)

	for _, route := range routes {
		path := route.Path
		if !strings.HasPrefix(path, "/api/") {
			path = "/api" + path
		}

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
		Summary:   route.Comment,
		Responses: make(map[string]Response, 3),
	}
	op.Responses["200"] = Response{Description: "Success"}
	badRequestContent := make(map[string]MediaTypeObject, 1)
	badRequestContent["application/json"] = MediaTypeObject{Schema: SchemaRef{Ref: "#/components/schemas/ErrorResponse"}}
	op.Responses["400"] = Response{Description: "Bad Request", Content: badRequestContent}
	internalErrorContent := make(map[string]MediaTypeObject, 1)
	internalErrorContent["application/json"] = MediaTypeObject{Schema: SchemaRef{Ref: "#/components/schemas/ErrorResponse"}}
	op.Responses["500"] = Response{Description: "Internal Error", Content: internalErrorContent}

	if route.Comment == "" {
		op.Summary = route.Handler
	}

	// 添加tag（仅使用显式指定的tag）
	if route.Tag != "" {
		op.Tags = make([]string, 0, 1)
		op.Tags = append(op.Tags, route.Tag)
	}

	// Extract path parameters from route pattern (e.g. {id})
	for segment := range strings.SplitSeq(route.Path, "/") {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			name := segment[1 : len(segment)-1]
			op.Parameters = append(op.Parameters, Parameter{
				Name:     name,
				In:       "path",
				Required: true,
				Schema:   Schema{Type: "integer"},
			})
		}
	}

	// For specific routes, add id as a query parameter
	if needsIdQueryParameter(route.Path, route.Handler) {
		op.Parameters = append(op.Parameters, Parameter{
			Name:     "id",
			In:       "query",
			Required: true,
			Schema:   Schema{Type: "integer"},
		})
	}

	// 根据handler名称推断请求和响应schema
	requestSchema := inferRequestSchema(route.Handler, route.Method)
	if requestSchema != "" {
		requestBodyContent := make(map[string]MediaTypeObject, 1)
		requestBodyContent["application/json"] = MediaTypeObject{Schema: SchemaRef{Ref: "#/components/schemas/" + requestSchema}}
		op.RequestBody = &RequestBody{
			Required: true,
			Content:  requestBodyContent,
		}
	}

	responseSchema := inferResponseSchema(route.Handler, route.Method)
	if responseSchema != "" {
		successContent := make(map[string]MediaTypeObject, 1)
		successContent["application/json"] = MediaTypeObject{Schema: SchemaRef{Ref: "#/components/schemas/" + responseSchema}}
		op.Responses["200"] = Response{
			Description: "Success",
			Content:     successContent,
		}
	}

	// GET请求且是Get*类型的handler，添加404响应
	if route.Method == "GET" && strings.HasPrefix(route.Handler, "Get") {
		notFoundContent := make(map[string]MediaTypeObject, 1)
		notFoundContent["application/json"] = MediaTypeObject{Schema: SchemaRef{Ref: "#/components/schemas/ErrorResponse"}}
		op.Responses["404"] = Response{Description: "Not Found", Content: notFoundContent}
	}

	return op
}

// needsIdQueryParameter 判断路由是否需要 id 查询参数
func needsIdQueryParameter(path, handler string) bool {
	// 需要查询参数的路由模式
	needsIdPaths := []string{"/help", "/expert", "/help/share", "/expert/share"}
	needsIdHandlers := []string{"GetHelp", "GetExpert", "GetHelpShare", "GetExpertShare"}

	if slices.Contains(needsIdPaths, path) {
		return true
	}
	if slices.Contains(needsIdHandlers, handler) {
		return true
	}

	return false
}

// inferResponseSchema 根据handler名称和方法推断响应schema名称
func inferResponseSchema(handler, method string) string {
	// 映射当前 user handler 的响应类型
	switch handler {
	case "Create":
		return "CreateUserResponse"
	case "Get":
		return "UserResponse"
	case "List":
		return "ListUserResponse"
	case "Update", "Delete":
		return "MessageResponse"
	default:
		if method == "POST" {
			return "CreateUserResponse"
		}
		if method == "PUT" || method == "DELETE" {
			return "MessageResponse"
		}
	}

	return ""
}

// inferRequestSchema 根据handler名称和方法推断请求schema名称
func inferRequestSchema(handler, method string) string {
	// 只有 POST 和 PUT 方法需要请求体
	if method != "POST" && method != "PUT" {
		return ""
	}

	// 映射规则：根据 handler 名称推断对应的 Request 类型
	switch handler {
	case "Create":
		return "CreateUserRequest"
	case "Update":
		return "UpdateUserRequest"
	default:
		if method == "POST" {
			return "CreateUserRequest"
		}
		return "UpdateUserRequest"
	}
}
