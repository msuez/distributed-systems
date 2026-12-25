package receiver

import (
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// count returns how many messages raw, a message of type kind, holds at any depth. It stops soon
// after limit, which also bounds how deep it goes. What is malformed is left for the decoder.
func count(raw []byte, kind protoreflect.MessageDescriptor, limit int) (n int) {
	for len(raw) > 0 && n <= limit {
		number, wire, size := protowire.ConsumeTag(raw)
		if size < 0 {
			return n
		}
		raw = raw[size:]
		if size = protowire.ConsumeFieldValue(number, wire, raw); size < 0 {
			return n
		}
		field := kind.Fields().ByNumber(number)
		if wire == protowire.BytesType && field != nil && field.Message() != nil {
			inner, _ := protowire.ConsumeBytes(raw)
			n += 1 + count(inner, field.Message(), limit-n-1)
		}
		raw = raw[size:]
	}
	return n
}
