package logger

import (
	"context"
	"time"
)

type LogIDKey string

var (
	__DefaultLogPath = "/home/www/logs/applogs/job/jobhandler/"
	DefaultLogIDKey  = LogIDKey("xxl-log-id")
)

func Info(logId int64, log string) { _ = "STUB: not implemented"; return }

func InfoWithContext(ctx context.Context, log string) { _ = "STUB: not implemented"; return }

func GetLogPath(nowTime time.Time) string { _ = "STUB: not implemented"; return "" }

func InitLogPath(logPath string) error { _ = "STUB: not implemented"; return nil }

func writeLog(logId int64, log string) error { _ = "STUB: not implemented"; return nil }

func ReadLog(logDateTim, logId int64, fromLineNum int32) (line int32, content string) {
	_ = "STUB: not implemented"
	return 0, ""
}
