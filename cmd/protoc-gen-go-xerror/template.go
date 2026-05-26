package main

import (
	_ "embed"
)

//go:embed xerror.go.tpl
var tpl string

type errorInfo struct {
	Name string // Greeter

	Comment string
	Number  int32
	Msg     string
}

type errorInfos struct {
	Errors []*errorInfo
}

func (s *errorInfos) execute() string { _ = "STUB: not implemented"; return "" }
