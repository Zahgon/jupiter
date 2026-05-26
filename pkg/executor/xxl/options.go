package xxl

import (
	"time"

	"github.com/go-basic/ipv4"
)

type Options struct {
	ServerAddr    string        `json:"address" toml:"address"`                //调度中心地址
	AccessToken   string        `json:"access_token" toml:"access_token"`      //请求令牌
	Timeout       time.Duration `json:"timeout" toml:"timeout"`                //接口超时时间
	ExecutorIp    string        `json:"executor_ip" toml:"executor_ip"`        //本地(执行器)IP(可自行获取)
	ExecutorPort  string        `json:"port" toml:"port"`                      //本地(执行器)端口
	RegistryKey   string        `json:"appname" toml:"appname"`                //执行器名称
	RegistryGroup string        `json:"registry_group " toml:"registry_group"` //执行器组，默认EXECUTOR
	LogDir        string        `json:"log_dir" toml:"log_dir"`                //日志目录
	Switch        bool          `json:"switch" toml:"switch"`                  //开关
	Debug         bool          `json:"debug" toml:"debug"`                    //开关
}

var (
	DefaultExecutorPort  = "59000"
	DefaultAccessToken   = "jupiter-task-token"
	DefaultRegistryKey   = "jupiter-demo-app"
	DefaultRegistryGroup = "EXECUTOR"
	DefaultSwitch        = true
	DefaultExecuteIp     = ipv4.LocalIP()
)

func DefaultOptions() *Options { _ = "STUB: not implemented"; return nil }

func DefaultConfig() *Options {
	_ = "STUB: not implemented"
	// 加载框架默认Options
	return nil
}

// 加载用户自定义Options

func (options *Options) Build() *JobExecutor {
	_ = "STUB: not implemented"
	// 校验配置项，如果校验失败将会panic
	return nil
}

// 创建执行器

type Option func(o *Options)

func CheckOptions(opts *Options) {
	_ = "STUB: not implemented"
	// 校验调度中心地址
	return
}

// TODO:others check

// 设置调度中心地址
func ServerAddr(addr string) Option { _ = "STUB: not implemented"; return *new(Option) }

// 请求令牌
func AccessToken(token string) Option { _ = "STUB: not implemented"; return *new(Option) }

// 设置执行器IP
func ExecutorHost(ip string) Option { _ = "STUB: not implemented"; return *new(Option) }

// 设置执行器端口
func ExecutorPort(port string) Option { _ = "STUB: not implemented"; return *new(Option) }

// 设置执行器标识
func RegistryKey(registryKey string) Option { _ = "STUB: not implemented"; return *new(Option) }

// 设置执行器组
func RegistryGroup(registryGroup string) Option { _ = "STUB: not implemented"; return *new(Option) }

// 设置默认开关
func Switch(s bool) Option { _ = "STUB: not implemented"; return *new(Option) }

// 本地调试
func Debug() Option { _ = "STUB: not implemented"; return *new(Option) }
