package redis

import (
	"net/http"
	"sync"

	"github.com/go-redis/redis/v8"
	jsoniter "github.com/json-iterator/go"

	"github.com/douyu/jupiter/pkg/server/governor"
)

var instances = sync.Map{}

type storeRedis struct {
	ClientCluster *redis.ClusterClient
	ClientStub    *redis.Client
}

func init() {
	governor.HandleFunc("/debug/redis/stats", func(w http.ResponseWriter, r *http.Request) {
		_ = jsoniter.NewEncoder(w).Encode(stats())
	})
	go monitor()
}
func monitor() { _ = "STUB: not implemented"; return }

// stats
func stats() (stats map[string]interface{}) { _ = "STUB: not implemented"; return nil }
