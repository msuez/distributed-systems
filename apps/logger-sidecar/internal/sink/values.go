package sink

import (
	"math"
	"strconv"

	common "go.opentelemetry.io/proto/otlp/common/v1"
)

// plain turns an OTLP value into one that encodes as the JSON a reader expects.
func plain(v *common.AnyValue) any {
	switch held := v.GetValue().(type) {
	case *common.AnyValue_StringValue:
		return held.StringValue
	case *common.AnyValue_BoolValue:
		return held.BoolValue
	case *common.AnyValue_IntValue:
		return held.IntValue
	case *common.AnyValue_DoubleValue:
		// JSON has no way to write these.
		if math.IsNaN(held.DoubleValue) || math.IsInf(held.DoubleValue, 0) {
			return strconv.FormatFloat(held.DoubleValue, 'g', -1, 64)
		}
		return held.DoubleValue
	case *common.AnyValue_BytesValue:
		return held.BytesValue
	case *common.AnyValue_ArrayValue:
		items := make([]any, len(held.ArrayValue.GetValues()))
		for i, item := range held.ArrayValue.GetValues() {
			items[i] = plain(item)
		}
		return items
	case *common.AnyValue_KvlistValue:
		return values(held.KvlistValue.GetValues())
	}
	return nil
}

func values(list []*common.KeyValue) map[string]any {
	out := make(map[string]any, len(list))
	for _, attribute := range list {
		out[attribute.GetKey()] = plain(attribute.GetValue())
	}
	return out
}
