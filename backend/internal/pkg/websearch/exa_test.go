package websearch

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type exaRoundTripFunc func(*http.Request) (*http.Response, error)

func (f exaRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func exaTestClient(status int, body string, seen *http.Request, seenBody *[]byte) *http.Client {
	return &http.Client{Transport: exaRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		*seen = *r
		b, _ := io.ReadAll(r.Body)
		*seenBody = b
		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
		}, nil
	})}
}

func TestExaProvider_Name(t *testing.T) {
	require.Equal(t, "exa", NewExaProvider("key", nil).Name())
}

func TestManagerBuildsExaProvider(t *testing.T) {
	p := (&Manager{}).buildProvider(ProviderConfig{Type: ProviderTypeExa, APIKey: "k"}, nil)
	require.IsType(t, &ExaProvider{}, p)
}

func TestExaProvider_Search(t *testing.T) {
	var seen http.Request
	var seenBody []byte
	resp := `{"requestId":"r1","results":[` +
		`{"url":"https://go.dev","title":"Go","publishedDate":"2026-10-01T00:00:00.000Z","highlights":["Go is a language.","It compiles fast."]},` +
		`{"url":"https://example.com","title":"Example","publishedDate":null,"highlights":[]}]}`
	p := (&Manager{}).buildProvider(ProviderConfig{Type: ProviderTypeExa, APIKey: "exa-key"},
		exaTestClient(http.StatusOK, resp, &seen, &seenBody))

	out, err := p.Search(context.Background(), SearchRequest{Query: "golang", MaxResults: 3})

	require.NoError(t, err)
	require.Equal(t, http.MethodPost, seen.Method)
	require.Equal(t, "https://api.exa.ai/search", seen.URL.String())
	require.Equal(t, "exa-key", seen.Header.Get("x-api-key"))
	require.Equal(t, "application/json", seen.Header.Get("Content-Type"))
	var body map[string]any
	require.NoError(t, json.Unmarshal(seenBody, &body))
	require.Equal(t, map[string]any{
		"query":      "golang",
		"numResults": float64(3),
		"contents":   map[string]any{"highlights": true},
	}, body)

	require.Equal(t, "golang", out.Query)
	require.Equal(t, ProviderTypeExa, out.Provider)
	require.Equal(t, []SearchResult{
		{URL: "https://go.dev", Title: "Go", Snippet: "Go is a language.\nIt compiles fast.", PageAge: "2026-10-01T00:00:00.000Z"},
		{URL: "https://example.com", Title: "Example"},
	}, out.Results)
}

func TestExaProvider_SearchDefaultsNumResults(t *testing.T) {
	var seen http.Request
	var seenBody []byte
	p := NewExaProvider("k", exaTestClient(http.StatusOK, `{"results":[]}`, &seen, &seenBody))

	_, err := p.Search(context.Background(), SearchRequest{Query: "q"})

	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, json.Unmarshal(seenBody, &body))
	require.Equal(t, float64(defaultMaxResults), body["numResults"])
}

func TestExaProvider_SearchHTTPError(t *testing.T) {
	var seen http.Request
	var seenBody []byte
	p := NewExaProvider("bad", exaTestClient(http.StatusUnauthorized, `{"error":"invalid api key"}`, &seen, &seenBody))

	_, err := p.Search(context.Background(), SearchRequest{Query: "q"})

	require.ErrorContains(t, err, "exa: status 401")
}

func TestExaProviderSearchMapsResultsAndKeepsCredentialsOutOfRequests(t *testing.T) {
	var gotAuth string
	var gotMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("x-api-key")
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"requestId":"exa-request-1","results":[{"title":"Example","url":"https://example.com","highlights":["A useful result","Second highlight"]},{"title":"Unsafe","url":"javascript:alert(1)"}]}`))
	}))
	defer server.Close()

	provider := newExaProviderWithEndpoint("secret-exa-key", server.URL, server.Client())
	result, err := provider.Search(context.Background(), SearchRequest{Query: "hello", MaxResults: 3})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want POST", gotMethod)
	}
	if gotAuth != "secret-exa-key" {
		t.Fatalf("x-api-key = %q, want configured key", gotAuth)
	}
	if len(result.Results) != 1 || result.Results[0].Snippet != "A useful result" {
		t.Fatalf("unexpected result mapping: %#v", result.Results)
	}
	if strings.Contains(result.Results[0].Snippet, "secret-exa-key") {
		t.Fatal("provider result must not contain the API key")
	}
}

func TestExaProviderReturnsTypedUpstreamStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"upstream busy"}`))
	}))
	defer server.Close()

	provider := newExaProviderWithEndpoint("key", server.URL, server.Client())
	_, err := provider.Search(context.Background(), SearchRequest{Query: "hello"})
	if err == nil {
		t.Fatal("expected upstream error")
	}
	statusErr, ok := err.(*UpstreamStatusError)
	if !ok {
		t.Fatalf("error type = %T, want *UpstreamStatusError", err)
	}
	if statusErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", statusErr.StatusCode, http.StatusBadGateway)
	}
}

func TestExaProvider_DirectRequestRetainsMobileLimits(t *testing.T) {
	var seen http.Request
	var seenBody []byte
	p := NewExaProvider(" exa-key ", exaTestClient(http.StatusOK, `{"results":[]}`, &seen, &seenBody))
	out, err := p.Search(context.Background(), SearchRequest{Query: " golang ", MaxResults: 50})
	require.NoError(t, err)
	require.Equal(t, "golang", out.Query)
	require.Equal(t, "exa-key", seen.Header.Get("x-api-key"))
	require.JSONEq(t, `{"query":"golang","type":"auto","numResults":10,"contents":{"highlights":{"maxCharacters":500}}}`, string(seenBody))
}
