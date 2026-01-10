package middleware

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	"github.com/turtlepavlo/event-searching/internal/lib/telemetry"
	config "github.com/turtlepavlo/event-searching/internal/transport/http"
)

func AccessLog(config config.Config, zapLog *zap.Logger) func(http.Handler) http.Handler {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-searching/internal/transport/http/middleware-logger")

	if !config.LoggerEnabled {
		return func(next http.Handler) http.Handler { return next }
	}

	if zapLog == nil {
		zapLog = zap.NewNop()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, span := tracer.Start(r.Context(), "HTTP Request",
				trace.WithAttributes(
					attribute.String("http.method", r.Method),
					attribute.String("http.url", r.URL.Path),
				),
			)
			defer span.End()

			r = r.WithContext(ctx)

			startTime := time.Now()
			next.ServeHTTP(w, r)

			zapLog.Named("http").Info("request processed",
				append([]zap.Field{
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.String("query", r.URL.RawQuery),
					zap.Duration("duration", time.Since(startTime)),
					zap.String("user_agent", r.UserAgent()),
				}, telemetry.TraceFields(ctx)...)...,
			)
		})
	}
}
