package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/status"
)

// ErrorClass names the kind of err: its SQLSTATE, gRPC code or type. It never returns the
// message, which may quote what a person sent.
func ErrorClass(err error) string {
	var sql interface{ SQLState() string }
	var remote interface{ GRPCStatus() *status.Status }
	switch {
	case errors.As(err, &sql):
		return sql.SQLState()
	case errors.As(err, &remote):
		return remote.GRPCStatus().Code().String()
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	case errors.Is(err, context.Canceled):
		return "canceled"
	}
	for inner := errors.Unwrap(err); inner != nil; inner = errors.Unwrap(err) {
		err = inner
	}
	return fmt.Sprintf("%T", err)
}

// Fail marks span as failed with the class of err.
func Fail(span trace.Span, err error) {
	class := ErrorClass(err)
	span.SetStatus(codes.Error, class)
	span.SetAttributes(attribute.String("error.type", class))
}

// errorInterval keeps a missing collector from filling the output.
const errorInterval = time.Minute

func newErrorHandler(log *slog.Logger) otel.ErrorHandler {
	var last atomic.Int64
	return otel.ErrorHandlerFunc(func(err error) {
		now, previous := time.Now().UnixNano(), last.Load()
		if now-previous >= int64(errorInterval) && last.CompareAndSwap(previous, now) {
			log.Warn("telemetry failed", "error", err)
		}
	})
}
