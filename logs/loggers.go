package logs

import (
	"context"
	"fmt"

	"github.com/Phatthanaphone/go-structure/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger
var err error

func init() {
	cfg := zap.NewProductionConfig()
	// ECS field names for Elastic/Kibana
	cfg.EncoderConfig.TimeKey = "@timestamp"
	cfg.EncoderConfig.LevelKey = "log.level"
	cfg.EncoderConfig.MessageKey = "message"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	cfg.EncoderConfig.StacktraceKey = ""
	cfg.InitialFields = map[string]interface{}{"service.name": config.GetEnv("app.name", "go-structure")}
	log, err = cfg.Build(zap.AddCallerSkip(1))
	if err != nil {
		fmt.Println(err)
		return
	}
}

// Info logs with ECS fields: @timestamp, log.level, message, trace.id, service.name
func Info(message string, ctx context.Context, fields ...zap.Field) {
	if id := ctx.Value("requestid"); id != nil {
		fields = append(fields, zap.String("trace.id", fmt.Sprint(id)))
	}
	log.Info(message, fields...)
}

// Warn logs with ECS fields
func Warn(message string, ctx context.Context, fields ...zap.Field) {
	if id := ctx.Value("requestid"); id != nil {
		fields = append(fields, zap.String("trace.id", fmt.Sprint(id)))
	}
	log.Warn(message, fields...)
}

// Error logs with ECS fields: @timestamp, log.level, message, error.message, trace.id, service.name
func Error(message interface{}, ctx context.Context, fields ...zap.Field) {
	if id := ctx.Value("requestid"); id != nil {
		fields = append(fields, zap.String("trace.id", fmt.Sprint(id)))
	}
	switch v := message.(type) {
	case error:
		fields = append(fields, zap.String("error.message", v.Error()))
		log.Error(v.Error(), fields...)
	case string:
		log.Error(v, fields...)
	default:
		log.Error(fmt.Sprint(v), fields...)
	}
}

// Debug logs with ECS fields
func Debug(message string, fields ...zap.Field) {
	log.Debug(message, fields...)
}
