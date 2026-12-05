package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
)

type pelicanTestContextKey struct{}

type pelicanTestOptions struct {
	directOAuth401        *bool
	directOAuthRevoked401 *bool
	nativeOAuthTransport  *bool
	qualityBatch          *QualityBatchEvidence
	prompt                string
	reasoningEffort       string
	testChannel           string
	observeOnly           bool
}

// Keep Pelican and manual quality probes isolated from ordinary account health
// signals. The fork's shared probe key is qualityIsolationProbeKey.
func withPelicanTestOptions(ctx context.Context, options pelicanTestOptions) context.Context {
	ctx = context.WithValue(ctx, qualityIsolationProbeKey{}, true)
	return context.WithValue(ctx, pelicanTestContextKey{}, options)
}

func pelicanTestOptionsFromContext(ctx context.Context) (pelicanTestOptions, bool) {
	options, ok := ctx.Value(pelicanTestContextKey{}).(pelicanTestOptions)
	return options, ok
}

// Bound memory before writing generated SSE into the in-memory recorder.
type pelicanRecorder struct {
	*httptest.ResponseRecorder
	cancel   context.CancelFunc
	overflow bool
}

func (w *pelicanRecorder) Write(data []byte) (int, error) {
	if w.overflow || w.Body.Len()+len(data) > 4<<20 {
		w.overflow = true
		if w.cancel != nil {
			w.cancel()
		}
		return 0, io.ErrShortWrite
	}
	return w.ResponseRecorder.Write(data)
}

func (w *pelicanRecorder) WriteString(data string) (int, error) {
	return w.Write([]byte(data))
}

func parsePelicanOutput(body string) (string, string) {
	output, message := parseTestSSEOutput(body)
	complete := false
	for _, line := range strings.Split(body, "\n") {
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		var event TestEvent
		if json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data:"))), &event) != nil {
			continue
		}
		if event.Type == "test_complete" {
			complete = event.Success
			if !event.Success && message == "" {
				message = "Generation did not complete successfully"
			}
		}
	}
	if !complete && message == "" {
		message = "Generation stream ended before completion"
	}
	return output, message
}
