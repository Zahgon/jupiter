package xlog

import (
	"go.uber.org/zap/zapcore"
)

// hook does capture metrics like log number group by level, etc ...
func hook(e zapcore.Entry) error { _ = "STUB: not implemented"; return nil }
