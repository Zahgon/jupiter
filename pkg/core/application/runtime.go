package application

import (
	"os"
)

var (
	appHost  = os.Getenv("JUPITER_APP_HOST")
	hostname string
)

func init() {
	hn, err := os.Hostname()
	if err != nil {
		panic(err)
	}

	hostname = hn
}

// 通用状态信息
type RuntimeStats struct {
	IP       string `json:"ip"`
	Hostname string `json:"hostname"`
	Time     string `json:"time"` // 每次展示数据的时间
	Err      string `json:"err"`
}

func NewRuntimeStats() RuntimeStats { _ = "STUB: not implemented"; return *new(RuntimeStats) }

// Hostname gets hostname.
func Hostname() string {
	_ = "STUB: not implemented"

	// EnvServerHost gets JUPITER_APP_HOST.
	return ""
}

func EnvServerHost() string { _ = "STUB: not implemented"; return "" }
