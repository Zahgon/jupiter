package main

import (
	_ "embed"
)

//go:embed echo.go.tpl
var tpl string

type service struct {
	Name     string // Greeter
	FullName string // helloworld.Greeter
	FilePath string // api/helloworld/helloworld.proto

	Methods   []*method
	MethodSet map[string]*method
}

func (s *service) execute() string { _ = "STUB: not implemented"; return "" }

// InterfaceName service interface name
func (s *service) InterfaceName() string { _ = "STUB: not implemented"; return "" }

type method struct {
	Name    string // SayHello
	Num     int    // 一个 rpc 方法可以对应多个 http 请求
	Request string // SayHelloReq
	Reply   string // SayHelloResp
	// http_rule
	Path         string // 路由
	Method       string // HTTP Method
	Body         string
	ResponseBody string
	Comment      string
}

// HandlerName for gin handler name
func (m *method) HandlerName() string { _ = "STUB: not implemented"; return "" }

// HasPathParams 是否包含路由参数
func (m *method) HasPathParams() bool { _ = "STUB: not implemented"; return false }

// initPathParams 转换参数路由 {xx} --> :xx
func (m *method) initPathParams() { _ = "STUB: not implemented"; return }
