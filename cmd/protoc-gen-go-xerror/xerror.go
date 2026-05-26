package main

import (
	"github.com/douyu/jupiter/pkg"
	"google.golang.org/protobuf/compiler/protogen"
)

var version = pkg.JupiterVersion()

const (
	xerrorPkg          = protogen.GoImportPath("github.com/douyu/jupiter/pkg/util/xerror")
	deprecationComment = "// Deprecated: Do not use."
)

// generateFile generates a _error.pb.go file.
func generateFile(gen *protogen.Plugin, file *protogen.File) *protogen.GeneratedFile {
	_ = "STUB: not implemented"
	return nil
}

func genErrors(gen *protogen.Plugin, file *protogen.File) *errorInfos {
	_ = "STUB: not implemented"
	return nil
}

func protocVersion(gen *protogen.Plugin) string { _ = "STUB: not implemented"; return "" }
