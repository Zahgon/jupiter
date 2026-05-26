package redis

// ClusterOptions 集群配置信息
type ClusterOptions struct {
	Config
}

// ClusterConfig 集群模式
func ClusterConfig(name string) *ClusterOptions { _ = "STUB: not implemented"; return nil }

func RawClusterConfig(key string) *ClusterOptions { _ = "STUB: not implemented"; return nil }

// DefaultClusterOption default option ...
func DefaultClusterOption() *ClusterOptions { _ = "STUB: not implemented"; return nil }
