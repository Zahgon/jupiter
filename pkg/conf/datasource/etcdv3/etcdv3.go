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

package etcdv3

import (
	"context"

	"github.com/douyu/jupiter/pkg/client/etcdv3"
	"github.com/douyu/jupiter/pkg/conf"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type etcdv3DataSource struct {
	propertyKey         string
	lastUpdatedRevision int64
	client              *etcdv3.Client
	// cancel is the func, call cancel will stop watching on the propertyKey
	cancel context.CancelFunc
	// closed indicate whether continuing to watch on the propertyKey
	// closed util.AtomicBool

	// logger *xlog.Logger

	changed chan struct{}
}

// NewDataSource new a etcdv3DataSource instance.
// client is the etcdv3 client, it must be useful and should be release by User.
func NewDataSource(client *etcdv3.Client, key string, watch bool) conf.DataSource {
	_ = "STUB: not implemented"
	return *new(conf.DataSource)
}

type config struct {
	Content  string `json:"content"`
	Metadata struct {
		Timestamp int      `json:"timestamp"`
		Version   string   `json:"version"`
		Format    string   `json:"format"`
		Paths     []string `json:"paths"`
	} `json:"metadata"`
}

// ReadConfig ...
func (s *etcdv3DataSource) ReadConfig() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// IsConfigChanged ...
func (s *etcdv3DataSource) IsConfigChanged() <-chan struct{} { _ = "STUB: not implemented"; return nil }

func (s *etcdv3DataSource) handle(resp *clientv3.WatchResponse) { _ = "STUB: not implemented"; return }

func (s *etcdv3DataSource) watch() { _ = "STUB: not implemented"; return }

// Close ...
func (s *etcdv3DataSource) Close() error { _ = "STUB: not implemented"; return nil }
