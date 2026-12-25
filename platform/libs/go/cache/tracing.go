package cache

import (
	"context"
	"errors"
	"strings"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/platform/libs/go/telemetry"
)

// tracing makes a span of each command of a traced call. It records the name of the command only:
// keys and values can identify a person.
type tracing struct{}

func (tracing) DialHook(next redis.DialHook) redis.DialHook { return next }

func (tracing) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		return traced(ctx, strings.ToUpper(cmd.Name()), func(ctx context.Context) error { return next(ctx, cmd) })
	}
}

func (tracing) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		return traced(ctx, "PIPELINE", func(ctx context.Context) error { return next(ctx, cmds) })
	}
}

func traced(ctx context.Context, operation string, run func(context.Context) error) error {
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return run(ctx)
	}
	ctx, span := otel.Tracer("distributed-systems/cache").Start(ctx, operation,
		trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(
			attribute.String("db.system.name", "redis"), attribute.String("db.operation.name", operation)))
	defer span.End()
	err := run(ctx)
	// A missing key is an answer, and a script not loaded yet is sent again in full.
	if err != nil && !errors.Is(err, redis.Nil) && !redis.HasErrorPrefix(err, "NOSCRIPT") {
		telemetry.Fail(span, err)
	}
	return err
}
