package redis

import (
	"github.com/go-redis/redis/v8"
)

type ClusterClient struct {
	redis.ClusterClient
}

// ClusterSingleton returns a singleton client conn.
func (config *ClusterOptions) ClusterSingleton() (*ClusterClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// MustClusterSingleton panics when error found.
func (config *ClusterOptions) MustClusterSingleton() *ClusterClient {
	_ = "STUB: not implemented"
	return nil
}

// MustClusterBuild panics when error found.
func (config *ClusterOptions) MustClusterBuild() *ClusterClient {
	_ = "STUB: not implemented"
	return nil
}

// BuildCluster ..
func (config *ClusterOptions) BuildCluster() (*ClusterClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (config *ClusterOptions) buildCluster() (*ClusterClient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
