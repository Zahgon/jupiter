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

package pkg

import (
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/douyu/jupiter/pkg/core/constant"
)

const jupiterVersion = "v0.11.13"

var (
	startTime string
	goVersion string
)

// build info
/*

 */
var (
	appName         string
	appID           string
	hostName        string
	buildAppVersion string
	buildUser       string
	buildHost       string
	buildStatus     string
	buildTime       string
)

func init() {
	if appName == "" {
		appName = os.Getenv(constant.EnvAppName)
		if appName == "" {
			appName = filepath.Base(os.Args[0])
		}
	}
	if appID == "" {
		appID = os.Getenv(constant.EnvAppID)
		if appID == "" {
			appID = "1234567890"
		}
	}
	name, err := os.Hostname()
	if err != nil {
		name = "unknown"
	}
	hostName = name
	startTime = time.Now().Format("2006-01-02 15:04:05")
	SetBuildTime(buildTime)
	goVersion = runtime.Version()
	InitEnv()
}

// Name gets application name.
func Name() string {
	_ = "STUB: not implemented"

	// SetName set app anme
	return ""
}

func SetName(s string) {
	_ = "STUB: not implemented"

	// AppID get appID
	return
}

func AppID() string {
	_ = "STUB: not implemented"

	// SetAppID set appID
	return ""
}

func SetAppID(s string) {
	_ = "STUB: not implemented"

	// AppVersion get buildAppVersion
	return
}

func AppVersion() string { _ = "STUB: not implemented"; return "" }

// SetAppVersion set appVersion
func SetAppVersion(s string) { _ = "STUB: not implemented"; return }

// JupiterVersion get jupiterVersion
func JupiterVersion() string { _ = "STUB: not implemented"; return "" }

// todo: jupiterVersion is const not be set
// func SetJupiterVersion(s string) {
// 	jupiterVersion = s
// }

// BuildTime get buildTime
func BuildTime() string {
	_ = "STUB: not implemented"

	// BuildUser get buildUser
	return ""
}

func BuildUser() string {
	_ = "STUB: not implemented"

	// BuildHost get buildHost
	return ""
}

func BuildHost() string {
	_ = "STUB: not implemented"

	// SetBuildTime set buildTime
	return ""
}

func SetBuildTime(param string) { _ = "STUB: not implemented"; return }

// HostName get host name
func HostName() string {
	_ = "STUB: not implemented"

	// StartTime get start time
	return ""
}

func StartTime() string {
	_ = "STUB: not implemented"

	// GoVersion get go version
	return ""
}

func GoVersion() string { _ = "STUB: not implemented"; return "" }

func LogDir() string {
	_ = "STUB: not implemented"
	// LogDir gets application log directory.
	return ""
}

// k8s 环境

// PrintVersion print formated version info
func PrintVersion() { _ = "STUB: not implemented"; return }
