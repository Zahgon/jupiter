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

package xgin

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/douyu/jupiter/pkg/xlog"
)

var (
	dunno     = []byte("???")
	centerDot = []byte("·")
	dot       = []byte(".")
	slash     = []byte("/")
)

func extractAID(ctx *gin.Context) string { _ = "STUB: not implemented"; return "" }

// recoveryMiddleware handles panic recovery
func recoveryMiddleware(logger *xlog.Logger) gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}

// If the connection is dead, we can't write a status to it.

// nolint: errcheck

// slowLogMiddleware logs slow requests
func slowLogMiddleware(logger *xlog.Logger, slowThreshold time.Duration) gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}

// stack returns a nicely formatted stack frame, skipping skip frames.
func stack(skip int) []byte { _ = "STUB: not implemented"; return nil }

// the returned data
// As we loop, we open files and read them. These variables record the currently
// loaded file.

// Skip the expected number of frames

// Print this much at least.  If we can't find the source, it won't show.

// source returns a space-trimmed slice of the n'th line.
func source(lines [][]byte, n int) []byte {
	_ = "STUB: not implemented"
	// in stack trace, lines are 1-indexed but our array is 0-indexed
	return nil
}

// function returns, if possible, the name of the function containing the PC.
func function(pc uintptr) []byte { _ = "STUB: not implemented"; return nil }

// The name includes the path name to the package, which is unnecessary
// since the file name is already included.  Plus, it has center dots.
// That is, we see
//	runtime/debug.*T·ptrmethod
// and want
//	*T.ptrmethod
// Also the package path might contains dot (e.g. code.google.com/...),
// so first eliminate the path prefix

// func timeFormat(t time.Time) string {
// 	timeString := t.Format("2006/01/02 - 15:04:05")
// 	return timeString
// }

func metricServerInterceptor() gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}

func traceServerInterceptor() gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}
