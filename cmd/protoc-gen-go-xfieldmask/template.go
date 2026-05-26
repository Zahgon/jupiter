package main

import (
	_ "embed"
)

//go:embed fieldmask.go.tpl
var tpl string

type service struct {
	Name     string
	FullName string
	FilePath string
	Message  []*message
}

type message struct {
	In                  bool
	Out                 bool
	RequestName         string
	ResponseName        string
	UpdateInFields      []*field
	UpdateOutFields     []*field
	IdentifyFieldGoName string
	IdentifyField       string
}

type field struct {
	UnderLineName string `json:"UnderLineName"`
	DotName       string `json:"DotName"`
}

type MsgType uint32

const (
	MsgTypeIn  MsgType = 1
	MsgTypeOut MsgType = 2
)

func (s *service) execute() string { _ = "STUB: not implemented"; return "" }

func (msg *message) RemovePrefix() { _ = "STUB: not implemented"; return }

func removePrefix(name string) string { _ = "STUB: not implemented"; return "" }

func toCamelCase(name string) string { _ = "STUB: not implemented"; return "" }
