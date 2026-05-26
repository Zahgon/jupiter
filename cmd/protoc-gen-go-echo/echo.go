package main

import (
	"github.com/douyu/jupiter/pkg"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/compiler/protogen"
)

var version = pkg.JupiterVersion()

const (
	httpPkg            = protogen.GoImportPath("net/http")
	contextPkg         = protogen.GoImportPath("context")
	echoPkg            = protogen.GoImportPath("github.com/labstack/echo/v4")
	metadataPkg        = protogen.GoImportPath("google.golang.org/grpc/metadata")
	deprecationComment = "// Deprecated: Do not use."
)

var methodSets = make(map[string]int)

// generateFile generates a _echo.pb.go file.
func generateFile(gen *protogen.Plugin, file *protogen.File) *protogen.GeneratedFile {
	_ = "STUB: not implemented"
	return nil
}

func genService(gen *protogen.Plugin, file *protogen.File, g *protogen.GeneratedFile, s *protogen.Service) {
	_ = "STUB: not implemented"
	return
}

// HTTP Server.

func genMethod(m *protogen.Method) []*method { _ = "STUB: not implemented"; return nil }

// 存在 http rule 配置

// 不存在走默认流程

func defaultMethod(m *protogen.Method) *method { _ = "STUB: not implemented"; return nil }

func buildHTTPRule(m *protogen.Method, rule *annotations.HttpRule) *method {
	_ = "STUB: not implemented"
	return nil
}

func buildMethodDesc(m *protogen.Method, httpMethod, path string) *method {
	_ = "STUB: not implemented"
	return nil
}

func protocVersion(gen *protogen.Plugin) string { _ = "STUB: not implemented"; return "" }
