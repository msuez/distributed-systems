// Package redact removes secrets and personal data from log records.
package redact

import (
	"slices"
	"strings"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
)

// Mask replaces what was removed.
const Mask = "[REDACTED]"

// sensitiveKeys are compared with the end of a normalized key, so that Set-Cookie, rescueToken and
// new_password match.
var sensitiveKeys = []string{"password", "token", "secret", "apikey", "authorization", "cookie", "email"}

// sensitive reports whether the value of key must not be kept, whatever it holds.
func sensitive(key string) bool {
	key = strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(key))
	return slices.ContainsFunc(sensitiveKeys, func(end string) bool { return strings.HasSuffix(key, end) })
}

// Request redacts every record of request in place.
func Request(request *collogs.ExportLogsServiceRequest) {
	for _, resource := range request.GetResourceLogs() {
		attributes(resource.GetResource().GetAttributes())
		for _, scope := range resource.GetScopeLogs() {
			attributes(scope.GetScope().GetAttributes())
			for _, record := range scope.GetLogRecords() {
				attributes(record.GetAttributes())
				value(record.GetBody())
				record.SeverityText = String(record.SeverityText)
				record.EventName = String(record.EventName)
			}
		}
	}
}

func attributes(list []*common.KeyValue) {
	for _, attribute := range list {
		if sensitive(attribute.Key) {
			attribute.Value = &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: Mask}}
			continue
		}
		attribute.Key = String(attribute.Key)
		value(attribute.GetValue())
	}
}

func value(v *common.AnyValue) {
	switch held := v.GetValue().(type) {
	case *common.AnyValue_StringValue:
		held.StringValue = String(held.StringValue)
	case *common.AnyValue_BytesValue:
		held.BytesValue = []byte(String(string(held.BytesValue)))
	case *common.AnyValue_ArrayValue:
		for _, item := range held.ArrayValue.GetValues() {
			value(item)
		}
	case *common.AnyValue_KvlistValue:
		attributes(held.KvlistValue.GetValues())
	}
}
