package xxl

import (
	"github.com/douyu/jupiter/pkg/executor"
)

// int64 to str
func Int64ToStr(i int64) string { _ = "STUB: not implemented"; return "" }

// str to int64
func StrToInt64(str string) int64 { _ = "STUB: not implemented"; return 0 }

// 执行任务回调
func returnCall(req *executor.RunReq, code int64, msg string) []byte {
	_ = "STUB: not implemented"
	return nil
}

// 杀死任务返回
func returnKill(req *killReq, code int64) []byte { _ = "STUB: not implemented"; return nil }

// 日志返回
func returnLog(req *logReq, code int64) []byte { _ = "STUB: not implemented"; return nil }

// 通用返回
func returnGeneral() []byte { _ = "STUB: not implemented"; return nil }

// 心跳返回
func returnHeatBeat(ip string) []byte { _ = "STUB: not implemented"; return nil }

// idle返回
func returnIdle(ip string, idle bool) []byte { _ = "STUB: not implemented"; return nil }

// 通用返回
func returnAuthError() []byte { _ = "STUB: not implemented"; return nil }
