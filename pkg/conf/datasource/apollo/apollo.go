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

package apollo

import (
	"github.com/douyu/jupiter/pkg/conf"
	"github.com/philchia/agollo/v4"
	"go.uber.org/zap"
)

type apolloDataSource struct {
	client      agollo.Client
	namespace   string
	propertyKey string
	changed     chan struct{}
}

// NewDataSource creates an apolloDataSource
func NewDataSource(conf *agollo.Conf, namespace string, key string) conf.DataSource {
	_ = "STUB: not implemented"
	return *new(conf.DataSource)
}

// ReadConfig reads config content from apollo
func (ap *apolloDataSource) ReadConfig() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// IsConfigChanged returns a chanel for notification when the config changed
func (ap *apolloDataSource) IsConfigChanged() <-chan struct{} {
	_ = "STUB: not implemented"

	// Close stops watching the config changed
	return nil
}

func (ap *apolloDataSource) Close() error { _ = "STUB: not implemented"; return nil }

type agolloLogger struct {
	sugar *zap.SugaredLogger
}

// Infof ...
func (l *agolloLogger) Infof(format string, args ...interface{}) { _ = "STUB: not implemented"; return }

// Errorf ...
func (l *agolloLogger) Errorf(format string, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}
