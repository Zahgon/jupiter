// Copyright 2022 Douyu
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

package rocketmq

import (
	"github.com/douyu/jupiter/pkg/core/hooks"
	"github.com/douyu/jupiter/pkg/xlog"
	"go.uber.org/zap"
)

type mqLogger struct {
	logger *zap.Logger
}

const (
	defaultCallerSkip = 2
)

func init() {
	hooks.Register(hooks.Stage_AfterLoadConfig, func() {
		SetLogger(xlog.Jupiter())
	})
}

func SetLogger(logger *zap.Logger) { _ = "STUB: not implemented"; return }

func (l *mqLogger) Debug(msg string, fields map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

func (l *mqLogger) Info(msg string, fields map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

// Here we reguard the info level as debug level

func (l *mqLogger) Warning(msg string, fields map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

func (l *mqLogger) Error(msg string, fields map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

func (l *mqLogger) Fatal(msg string, fields map[string]interface{}) {
	_ = "STUB: not implemented"
	return
}

func (l *mqLogger) Level(level string) { _ = "STUB: not implemented"; return }

func (l *mqLogger) OutputPath(path string) (err error) { _ = "STUB: not implemented"; return nil }
