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

package sentinel

import (
	"context"

	"github.com/alibaba/sentinel-golang/ext/datasource"
	"github.com/alibaba/sentinel-golang/util"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type etcdv3DataSource struct {
	datasource.Base
	propertyKey         string
	lastUpdatedRevision int64
	client              *clientv3.Client
	// cancel is the func, call cancel will stop watching on the propertyKey
	cancel context.CancelFunc
	// closed indicate whether continuing to watch on the propertyKey
	closed util.AtomicBool
}

func newDataSource(client *clientv3.Client, key string, handlers ...datasource.PropertyHandler) (*etcdv3DataSource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *etcdv3DataSource) Initialize() error { _ = "STUB: not implemented"; return nil }

func (s *etcdv3DataSource) ReadSource() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *etcdv3DataSource) doReadAndUpdate() error { _ = "STUB: not implemented"; return nil }

func (s *etcdv3DataSource) processWatchResponse(resp *clientv3.WatchResponse) {
	_ = "STUB: not implemented"
	return
}

func (s *etcdv3DataSource) watch() {
	_ = "STUB: not implemented"
	// Add watch for propertyKey from lastUpdatedRevision updated after Initializing
	return
}

// Stop watching if datasource had been closed.

func (s *etcdv3DataSource) Close() error {
	_ = "STUB: not implemented"
	// stop to watch property key.
	return nil
}
