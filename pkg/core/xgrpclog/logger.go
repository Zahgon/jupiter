package xgrpclog

import (
	"github.com/douyu/jupiter/pkg/core/hooks"
	"github.com/douyu/jupiter/pkg/xlog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	defaultCallerSkip = 4

	// See https://github.com/grpc/grpc-go/blob/v1.35.0/grpclog/loggerv2.go#L77-L86
	grpcLvlInfo  = 0
	grpcLvlWarn  = 1
	grpcLvlError = 2
	grpcLvlFatal = 3
)

var (
	grpcToZapLevel = map[int]zapcore.Level{
		grpcLvlInfo:  zapcore.DebugLevel,
		grpcLvlWarn:  zapcore.WarnLevel,
		grpcLvlError: zapcore.ErrorLevel,
		grpcLvlFatal: zapcore.FatalLevel,
	}
)

func init() {
	hooks.Register(hooks.Stage_AfterLoadConfig, func() {
		SetLogger(xlog.Jupiter())
	})
}

// SetLogger sets loggerWrapper to grpclog
func SetLogger(logger *xlog.Logger) { _ = "STUB: not implemented"; return }

// loggerWrapper wraps xlog.Logger into a LoggerV2.
type loggerWrapper struct {
	logger *xlog.Logger
	sugar  *zap.SugaredLogger
}

// Info logs to INFO log
func (l *loggerWrapper) Info(args ...interface{}) { _ = "STUB: not implemented"; return }

// Infoln logs to INFO log
func (l *loggerWrapper) Infoln(args ...interface{}) { _ = "STUB: not implemented"; return }

// Infof logs to INFO log
func (l *loggerWrapper) Infof(format string, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// Warning logs to WARNING log
func (l *loggerWrapper) Warning(args ...interface{}) { _ = "STUB: not implemented"; return }

// Warning logs to WARNING log
func (l *loggerWrapper) Warningln(args ...interface{}) { _ = "STUB: not implemented"; return }

// Warning logs to WARNING log
func (l *loggerWrapper) Warningf(format string, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// Error logs to ERROR log
func (l *loggerWrapper) Error(args ...interface{}) { _ = "STUB: not implemented"; return }

// Errorn logs to ERROR log
func (l *loggerWrapper) Errorln(args ...interface{}) { _ = "STUB: not implemented"; return }

// Errorf logs to ERROR log
func (l *loggerWrapper) Errorf(format string, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// Fatal logs to ERROR log
func (l *loggerWrapper) Fatal(args ...interface{}) { _ = "STUB: not implemented"; return }

// Fatalln logs to ERROR log
func (l *loggerWrapper) Fatalln(args ...interface{}) { _ = "STUB: not implemented"; return }

// Error logs to ERROR log
func (l *loggerWrapper) Fatalf(format string, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// v returns true for all verbose level.
func (l *loggerWrapper) V(v int) bool { _ = "STUB: not implemented"; return false }

func sprint(args ...interface{}) string { _ = "STUB: not implemented"; return "" }

func sprintf(format string, args ...interface{}) string { _ = "STUB: not implemented"; return "" }
