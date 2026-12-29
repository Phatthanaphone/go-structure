package middleware

import (
	"github.com/Phatthanaphone/go-structure/logs"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func LogInfo(ctx *fiber.Ctx) error {
	beginTime := time.Now()
	reqHeader := ctx.GetReqHeaders()
	reqPath := ctx.OriginalURL()

	if err := ctx.Next(); err != nil {
		return err
	}

	latency := time.Since(beginTime)
	resHeader := ctx.GetRespHeaders()

	logs.Info(
		"",
		ctx.Context(),
		zapcore.Field{
			Key:    "latency",
			Type:   zapcore.DurationType,
			String: latency.String(),
		},
		zap.Any("req_header", reqHeader),
		zap.Any("req_path", reqPath),
		zap.Any("res_header", resHeader),
		zap.Any("requester_ip", ctx.IP()),
	)

	return nil
}
