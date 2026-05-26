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

package mockserver

import (
	"net/http"
	"sync"
)

type notification struct {
	NamespaceName  string `json:"namespaceName,omitempty"`
	NotificationID int    `json:"notificationId,omitempty"`
}

type result struct {
	NamespaceName  string            `json:"namespaceName"`
	Configurations map[string]string `json:"configurations"`
	ReleaseKey     string            `json:"releaseKey"`
}

type mockServer struct {
	server http.Server

	lock          sync.Mutex
	notifications map[string]int
	config        map[string]map[string]string
}

// NotificationHandler ...
func (s *mockServer) NotificationHandler(rw http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

// ConfigHandler ...
func (s *mockServer) ConfigHandler(rw http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

var server *mockServer

// Set ...
func (s *mockServer) Set(namespace, key, value string) { _ = "STUB: not implemented"; return }

// Get ...
func (s *mockServer) Get(namespace string) map[string]string { _ = "STUB: not implemented"; return nil }

// Delete ...
func (s *mockServer) Delete(namespace, key string) { _ = "STUB: not implemented"; return }

// Set namespace's key value
func Set(namespace, key, value string) { _ = "STUB: not implemented"; return }

// Delete namespace's key
func Delete(namespace, key string) { _ = "STUB: not implemented"; return }

// Run mock server
func Run() error { _ = "STUB: not implemented"; return nil }

func init() {
	server = &mockServer{
		notifications: map[string]int{},
		config:        map[string]map[string]string{},
	}
	mux := http.NewServeMux()
	mux.Handle("/notifications/", http.HandlerFunc(server.NotificationHandler))
	mux.Handle("/configs/", http.HandlerFunc(server.ConfigHandler))
	server.server.Handler = mux
	server.server.Addr = ":16852"
}

// Close mock server
func Close() error { _ = "STUB: not implemented"; return nil }
