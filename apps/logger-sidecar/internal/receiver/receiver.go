// Package receiver accepts OTLP/HTTP logs.
package receiver

import (
	"compress/gzip"
	"errors"
	"io"
	"mime"
	"net/http"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/logger-sidecar/internal/pipeline"
)

const (
	protobufType = "application/x-protobuf"
	// maxDecoding bounds the memory that requests being decoded at once can take.
	maxDecoding = 2
)

// Buffer takes the requests.
type Buffer interface {
	// Offer queues a request and reports whether there was room.
	Offer(request *collogs.ExportLogsServiceRequest, size, values int) bool
	// Refuse counts a request that cannot be read and that the exporter will not send again.
	Refuse()
}

// Handler serves POST /v1/logs and GET /healthz. A body may not exceed maxBytes, before or after
// decompression, nor hold more than maxValues messages.
func Handler(buffer Buffer, maxBytes int64, maxValues int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	decoding := make(chan struct{}, maxDecoding)
	mux.HandleFunc("POST /v1/logs", func(w http.ResponseWriter, r *http.Request) {
		refuse := func(status int) {
			buffer.Refuse()
			w.WriteHeader(status)
		}
		if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != protobufType {
			refuse(http.StatusUnsupportedMediaType)
			return
		}
		select {
		case decoding <- struct{}{}:
			defer func() { <-decoding }()
		default:
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		raw, status := read(w, r, maxBytes)
		if status != http.StatusOK {
			refuse(status)
			return
		}
		request := &collogs.ExportLogsServiceRequest{}
		// Counted before decoding, which is what takes the memory.
		values := count(raw, request.ProtoReflect().Descriptor(), maxValues)
		if values > maxValues {
			refuse(http.StatusRequestEntityTooLarge)
			return
		}
		// Unknown fields are discarded: they would be forwarded without being redacted.
		if (proto.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(raw, request) != nil {
			refuse(http.StatusBadRequest)
			return
		}
		reply(w, buffer.Offer(request, len(raw), values), request)
	})
	return mux
}

// read returns the body, decompressed, or the status that refuses it.
func read(w http.ResponseWriter, r *http.Request, maxBytes int64) ([]byte, int) {
	var body io.Reader = http.MaxBytesReader(w, r.Body, maxBytes)
	switch r.Header.Get("Content-Encoding") {
	case "", "identity":
	case "gzip":
		opened, err := gzip.NewReader(body)
		if err != nil {
			return nil, http.StatusBadRequest
		}
		body = io.LimitReader(opened, maxBytes+1)
	default:
		return nil, http.StatusUnsupportedMediaType
	}
	raw, err := io.ReadAll(body)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge) || int64(len(raw)) > maxBytes:
		return nil, http.StatusRequestEntityTooLarge
	case err != nil:
		return nil, http.StatusBadRequest
	}
	return raw, http.StatusOK
}

// reply reports dropped records as rejected, which tells the exporter not to send them again.
func reply(w http.ResponseWriter, accepted bool, request *collogs.ExportLogsServiceRequest) {
	response := &collogs.ExportLogsServiceResponse{}
	if !accepted {
		response.PartialSuccess = &collogs.ExportLogsPartialSuccess{
			RejectedLogRecords: int64(pipeline.Records(request)), ErrorMessage: "buffer full",
		}
	}
	encoded, err := proto.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", protobufType)
	_, _ = w.Write(encoded)
}
