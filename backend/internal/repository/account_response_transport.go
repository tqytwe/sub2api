package repository

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreamstats"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type accountResponseTransport struct {
	base      http.RoundTripper
	accountID int64
}

func (t accountResponseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := service.ValidateOAuth429Upstream(req, t.accountID); err != nil {
		return nil, err
	}
	started := time.Now().UTC()
	resp, err := t.base.RoundTrip(req)
	if err == nil && resp != nil && req.Context().Err() == nil && isAccountInferenceRequest(req) {
		received := time.Now()
		if resp.Body != nil && (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity || resp.StatusCode == http.StatusBadGateway) {
			resp.Body = &accountErrorResponseBody{ReadCloser: resp.Body, ctx: req.Context(), account: t.accountID,
				status: resp.StatusCode, received: received, store: upstreamstats.Default}
		} else if resp.StatusCode != http.StatusRequestEntityTooLarge {
			upstreamstats.Default.Record(t.accountID, resp.StatusCode, received)
		}
		service.ObserveOAuth429HTTP(req, t.accountID, resp.StatusCode, started)
	}
	return resp, err
}

// Capture a bounded prefix from the caller's ordinary error-body read. Raw
// provider responses are never retained in the evidence store.
type accountErrorResponseBody struct {
	io.ReadCloser
	ctx       context.Context
	account   int64
	status    int
	received  time.Time
	store     *upstreamstats.Store
	once      sync.Once
	mu        sync.Mutex
	prefix    []byte
	complete  bool
	oversized bool
}

func (b *accountErrorResponseBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	const limit = 64 * 1024
	b.mu.Lock()
	if len(b.prefix)+n <= limit {
		b.prefix = append(b.prefix, p[:n]...)
	} else {
		b.oversized = true
	}
	if err != nil {
		b.complete = err == io.EOF
	}
	b.mu.Unlock()
	if err != nil {
		b.observe()
	}
	return n, err
}

func (b *accountErrorResponseBody) Close() error {
	err := b.ReadCloser.Close()
	b.observe()
	return err
}

func (b *accountErrorResponseBody) observe() {
	b.once.Do(func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.ctx.Err() == nil && b.complete && !b.oversized && service.IsUpstreamContextRejection(b.status, b.prefix) {
			return
		}
		b.store.Record(b.account, b.status, b.received)
	})
}

func isAccountInferenceRequest(req *http.Request) bool {
	if req.Method != http.MethodPost || req.URL == nil {
		return false
	}
	path := strings.TrimRight(req.URL.Path, "/")
	for _, suffix := range []string{"/messages", "/responses", "/responses/compact", "/chat/completions", "/completions", ":generateContent", ":streamGenerateContent"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}
