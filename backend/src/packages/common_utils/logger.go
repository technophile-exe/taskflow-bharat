package common_utils

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type contextKey string

const loggerKey contextKey = "logger"

var globalLogger *zap.SugaredLogger

func InitLogger(env string) *zap.SugaredLogger {
	var zapLogger *zap.Logger
	var err error

	if env == "production" {
		zapLogger, err = zap.NewProduction()
	} else {
		cfg := zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		zapLogger, err = cfg.Build()
	}
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}

	globalLogger = zapLogger.Sugar()
	return globalLogger
}

func GetLogger(ctx *context.Context) *zap.SugaredLogger {
	if ctx != nil {
		if logger, ok := (*ctx).Value(loggerKey).(*zap.SugaredLogger); ok && logger != nil {
			return logger
		}
	}
	if globalLogger != nil {
		return globalLogger
	}
	logger, _ := zap.NewDevelopment()
	return logger.Sugar()
}

func WithLogger(ctx context.Context, logger *zap.SugaredLogger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}
