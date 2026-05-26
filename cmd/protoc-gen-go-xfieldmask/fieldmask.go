package main

import (
	"github.com/douyu/jupiter/pkg"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var version = pkg.JupiterVersion()

const (
	googlefieldmaskPkg = protogen.GoImportPath("google.golang.org/protobuf/types/known/fieldmaskpb")
	pbfieldmaskPkg     = protogen.GoImportPath("github.com/douyu/jupiter/pkg/util/xfieldmask")
	deprecationComment = "// Deprecated: Do not use."
)

// generateFile generates a _fm.pb.go file.
func generateFile(gen *protogen.Plugin, file *protogen.File) *protogen.GeneratedFile {
	_ = "STUB: not implemented"
	return nil
}

func genService(gen *protogen.Plugin, file *protogen.File, g *protogen.GeneratedFile, s *protogen.Service) {
	_ = "STUB: not implemented"
	return
}

// 判断是否存在对应扩展字段

func genMessage(gen *protogen.Plugin, m *protogen.Method) *message {
	_ = "STUB: not implemented"
	return nil
}

// 找到标识字段并判断请求响应是否需要mask

// 写入所有mask的字段

// 递归遍历消息类型中的所有字段
func visitMessage(gen *protogen.Plugin, md protoreflect.MessageDescriptor, prefix string, msg *message, msgType MsgType) {
	_ = "STUB: not implemented"
	return
}

// 判断嵌套类型

func protocVersion(gen *protogen.Plugin) string { _ = "STUB: not implemented"; return "" }
