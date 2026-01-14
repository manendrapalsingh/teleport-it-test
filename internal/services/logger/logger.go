package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

var (
	instance  *zap.Logger
	once      sync.Once
	initError error
)

func (l LogLevel) zapLevel() zapcore.Level {
	switch l {
	case LogLevelDebug:
		return zapcore.DebugLevel
	case LogLevelInfo:
		return zapcore.InfoLevel
	case LogLevelWarn:
		return zapcore.WarnLevel
	case LogLevelError:
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func parseLogLevel(level string) LogLevel {
	switch level {
	case "debug":
		return LogLevelDebug
	case "info":
		return LogLevelInfo
	case "warn":
		return LogLevelWarn
	case "error":
		return LogLevelError
	default:
		return LogLevelInfo
	}

}

func NewLogger() (*zap.Logger, error) {

	level := parseLogLevel(os.Getenv("LOG_LEVEL"))

	cfg := zap.Config{
		Level:         zap.NewAtomicLevelAt(level.zapLevel()),
		Encoding:      "json",
		OutputPaths:   []string{"stdout"},
		EncoderConfig: zap.NewProductionEncoderConfig(),
	}

	return cfg.Build()
}

func Init() error {
	once.Do(func() {
		instance, initError = NewLogger()
	})
	return initError
}

func GetLogger() *zap.Logger {
	if instance == nil {
		panic("Logger not initialized")
	}
	return instance
}
