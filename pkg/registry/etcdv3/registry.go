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
	"sync"
	"time"

	"github.com/douyu/jupiter/pkg/client/etcdv3"
	"github.com/douyu/jupiter/pkg/registry"
	"github.com/douyu/jupiter/pkg/server"
	"go.etcd.io/etcd/api/v3/mvccpb"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type etcdv3Registry struct {
	ctx    context.Context
	client *etcdv3.Client
	kvs    sync.Map
	*Config
	cancel  context.CancelFunc
	rmu     *sync.RWMutex
	leaseID clientv3.LeaseID

	once sync.Once
}

const (
	// defaultRetryTimes default retry times
	defaultRetryTimes = 3
	// defaultKeepAliveTimeout is the default timeout for keepalive requests.
	defaultRegisterTimeout = 5 * time.Second
)

var _ registry.Registry = new(etcdv3Registry)

func newETCDRegistry(config *Config) (*etcdv3Registry, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (reg *etcdv3Registry) Kind() string {
	_ = "STUB: not implemented"

	// RegisterService register service to registry
	return ""
}

func (reg *etcdv3Registry) RegisterService(ctx context.Context, info *server.ServiceInfo) error {
	_ = "STUB: not implemented"
	return nil
}

// UnregisterService unregister service from registry
func (reg *etcdv3Registry) UnregisterService(ctx context.Context, info *server.ServiceInfo) error {
	_ = "STUB: not implemented"
	return nil
}

// ListServices list service registered in registry with name `name`
func (reg *etcdv3Registry) ListServices(ctx context.Context, prefix string) (services []*server.ServiceInfo, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// WatchServices watch service change event, then return address list
func (reg *etcdv3Registry) WatchServices(ctx context.Context, prefix string) (chan registry.Endpoints, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// var snapshot registry.Endpoints
// xstruct.CopyStruct(al, &snapshot)

// var snapshot registry.Endpoints
// xstruct.CopyStruct(al, &snapshot)

// case addresses <- snapshot:

func (reg *etcdv3Registry) unregister(ctx context.Context, key string) error {
	_ = "STUB: not implemented"
	return nil
}

// Close ...
func (reg *etcdv3Registry) Close() error { _ = "STUB: not implemented"; return nil }

func (reg *etcdv3Registry) registerMetric(ctx context.Context, info *server.ServiceInfo) error {
	_ = "STUB: not implemented"
	return nil
}

func (reg *etcdv3Registry) registerBiz(ctx context.Context, info *server.ServiceInfo) error {
	_ = "STUB: not implemented"
	return nil
}

func (reg *etcdv3Registry) registerKV(ctx context.Context, key, val string) error {
	_ = "STUB: not implemented"
	return nil
}

// opOptions = append(opOptions, clientv3.WithSerializable())

// 这里基于应用名为key做缓存，每个服务实例应该只需要创建一个lease，降低etcd的压力

// we use reg.ctx to manully cancel lease keepalive loop

func (reg *etcdv3Registry) getOrGrantLeaseID(ctx context.Context) (clientv3.LeaseID, error) {
	_ = "STUB: not implemented"
	return *new(clientv3.LeaseID), nil
}

func (reg *etcdv3Registry) getLeaseID() clientv3.LeaseID {
	_ = "STUB: not implemented"
	return *new(clientv3.LeaseID)
}

func (reg *etcdv3Registry) setLeaseID(leaseId clientv3.LeaseID) { _ = "STUB: not implemented"; return }

// doKeepAlive periodically sends keep alive requests to etcd server.
// when the keep alive request fails or timeout, it will try to re-establish the lease.
func (reg *etcdv3Registry) doKeepalive(ctx context.Context) { _ = "STUB: not implemented"; return }

// we should register again, because the leaseID is 0

// do register again, and retry 3 times

// wait registerAllKvs success

// when timeout happens
// we should cancel the context and retry again

// mark leaseID as 0 to retry register

// when done happens, we just receive the kac channel
// or wait the registry context done

// try do keepalive again
// when error or timeout happens, just continue and try again

// when error happens
// mark leaseID as 0 to retry register

// just record detailed keepalive info

func (reg *etcdv3Registry) registerKey(info *server.ServiceInfo) string {
	_ = "STUB: not implemented"
	return ""
}

func (reg *etcdv3Registry) registerValue(info *server.ServiceInfo) string {
	_ = "STUB: not implemented"
	return ""
}

func (reg *etcdv3Registry) registerAllKvs(ctx context.Context) error {
	_ = "STUB: not implemented"
	// do register again, and retry 3 times
	return nil
}

// all kvs stored in reg.kvs, and we can range this map to register again

func deleteAddrList(al *registry.Endpoints, prefix, scheme string, kvs ...*mvccpb.KeyValue) {
	_ = "STUB: not implemented"
	return
}

// 直接删除addr 因为Delete操作的value值为空

func updateAddrList(al *registry.Endpoints, prefix, scheme string, kvs ...*mvccpb.KeyValue) {
	_ = "STUB: not implemented"
	return
}

func isIPPort(addr string) bool { _ = "STUB: not implemented"; return false }

func getScheme(prefix string) string { _ = "STUB: not implemented"; return "" }
