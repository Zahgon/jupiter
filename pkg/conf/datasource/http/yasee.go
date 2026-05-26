// Copyright 2020 Douyu
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package http

import (
	"github.com/go-resty/resty/v2"
)

/*
基于http的配置轮询的配置获取
*/
type yaseeDataSource struct {
	lastRevision int64
	enableWatch  bool
	client       *resty.Client
	addr         string
	changed      chan struct{}
	data         string
}

// default client resp struct
type yaseeRes struct {
	Code int        `json:"code"`
	Msg  string     `json:"msg"`
	Data ConfigData `json:"data"`
}

// ConfigData ...
type ConfigData struct {
	Content      string `json:"content"`
	LastRevision int64  `json:"last_revision"`
}

// NewDataSource ...
func NewDataSource(addr string, enableWatch bool) *yaseeDataSource {
	_ = "STUB: not implemented"
	return nil
}

// ReadConfig ...
func (y *yaseeDataSource) ReadConfig() ([]byte, error) {
	_ = "STUB: not implemented"
	// 检查watch 如果watch为真，走长轮询逻辑
	return nil, nil
}

// IsConfigChanged ...
func (y *yaseeDataSource) IsConfigChanged() <-chan struct{} {
	_ = "STUB: not implemented"

	// Close ...
	return nil
}

func (y *yaseeDataSource) Close() error { _ = "STUB: not implemented"; return nil }

func (y *yaseeDataSource) watch() { _ = "STUB: not implemented"; return }

// client get err

// default code != 200 means not change

func (y *yaseeDataSource) updateConfig(data string, version int64) {
	_ = "STUB: not implemented"
	return
}

// record the config change data

func (y *yaseeDataSource) getConfigInner(addr string, enableWatch bool) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (y *yaseeDataSource) getConfig(addr string, enableWatch bool) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
