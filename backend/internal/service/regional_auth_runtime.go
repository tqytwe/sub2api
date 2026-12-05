package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/regional"
	"github.com/Wei-Shaw/sub2api/internal/regional/statelock"
)

// RegionalAuthRuntimeConfig is read from a provisioned secret JSON file.
// One stream per process in this first runtime implementation. No credentials
// or account data are included in status output or logs.
type RegionalAuthRuntimeConfig struct {
	Kind                    regional.SnapshotKind `json:"snapshot_kind,omitempty"`
	AuthUserIDs             []int64               `json:"allowed_user_ids,omitempty"`
	AuthLookupKey           []byte                `json:"auth_lookup_key,omitempty"`
	Mode                    string                `json:"mode"`
	Policy                  regional.Config       `json:"policy"`
	Keys                    map[string][]byte     `json:"keys"`
	KeyID                   string                `json:"key_id"`
	StateFile               string                `json:"state_file"`
	Bootstrap               bool                  `json:"bootstrap"`
	Endpoint                string                `json:"endpoint"`
	Listen                  string                `json:"listen"`
	CAFile                  string                `json:"ca_file"`
	CertFile                string                `json:"cert_file"`
	KeyFile                 string                `json:"key_file"`
	TrustedServerCertSHA256 string                `json:"trusted_server_cert_sha256,omitempty"`
	TrustedClientCertSHA256 []string              `json:"trusted_client_cert_sha256"`
	IntervalSeconds         int                   `json:"interval_seconds"`
	LifetimeSeconds         int                   `json:"lifetime_seconds"`
}

func readRegionalAuthConfig(path string) (RegionalAuthRuntimeConfig, error) {
	var c RegionalAuthRuntimeConfig
	f, err := os.Open(path)
	if err != nil {
		return c, errors.New("cannot open regional auth config")
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return c, errors.New("regional auth config too large or unreadable")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil {
		return c, errors.New("invalid regional auth config")
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return c, errors.New("trailing regional auth config")
	}
	if err := c.validate(); err != nil {
		return c, err
	}
	return c, nil
}
func (c RegionalAuthRuntimeConfig) validate() error {
	if c.Kind != regional.SnapshotAuth || len(c.AuthLookupKey) != 32 {
		return errors.New("regional auth requires an auth stream and lookup key")
	}
	seenUsers := make(map[int64]bool, len(c.AuthUserIDs))
	for _, id := range c.AuthUserIDs {
		if id <= 0 || seenUsers[id] {
			return errors.New("invalid regional user assignment")
		}
		seenUsers[id] = true
	}
	if err := c.Policy.Validate(); err != nil {
		return err
	}
	if c.Mode != "publisher" && c.Mode != "subscriber" {
		return errors.New("regional mode must be publisher or subscriber")
	}
	if c.IntervalSeconds < 1 || c.IntervalSeconds > 300 || c.LifetimeSeconds <= c.IntervalSeconds || int64(c.LifetimeSeconds) > c.Policy.MaxSnapshotAgeSeconds {
		return errors.New("invalid regional auth interval or lifetime")
	}
	if c.Listen == "" || c.CAFile == "" || c.CertFile == "" || c.KeyFile == "" || len(c.Keys[c.KeyID]) != 32 || len(c.TrustedClientCertSHA256) == 0 {
		return errors.New("regional TLS and encryption configuration required")
	}
	for _, pin := range c.TrustedClientCertSHA256 {
		if !validCertificatePin(pin) {
			return errors.New("invalid trusted client certificate fingerprint")
		}
	}
	if c.Mode == "subscriber" && !validCertificatePin(c.TrustedServerCertSHA256) {
		return errors.New("subscriber requires publisher certificate fingerprint")
	}
	if c.Mode == "subscriber" {
		u, err := url.Parse(c.Endpoint)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || c.StateFile == "" {
			return errors.New("regional subscriber requires state file and HTTPS endpoint")
		}
	}
	return nil
}

func validCertificatePin(pin string) bool {
	if len(pin) != 64 {
		return false
	}
	decoded, err := hex.DecodeString(pin)
	return err == nil && len(decoded) == sha256.Size
}
func verifyCertificatePin(certificates []*x509.Certificate, pin string) error {
	if len(certificates) == 0 || !validCertificatePin(pin) {
		return errors.New("untrusted regional peer certificate")
	}
	sum := sha256.Sum256(certificates[0].Raw)
	expected, _ := hex.DecodeString(pin)
	if subtle.ConstantTimeCompare(sum[:], expected) != 1 {
		return errors.New("untrusted regional peer certificate")
	}
	return nil
}
func verifyAnyCertificatePin(certificates []*x509.Certificate, pins []string) error {
	if len(certificates) == 0 {
		return errors.New("missing regional peer certificate")
	}
	sum := sha256.Sum256(certificates[0].Raw)
	for _, pin := range pins {
		expected, err := hex.DecodeString(pin)
		if err == nil && subtle.ConstantTimeCompare(sum[:], expected) == 1 {
			return nil
		}
	}
	return errors.New("untrusted regional peer certificate")
}

type regionalAuthStatus struct {
	Mode        string    `json:"mode"`
	Ready       bool      `json:"ready"`
	Attempts    uint64    `json:"attempts"`
	Failures    uint64    `json:"failures"`
	LastSuccess time.Time `json:"last_success"`
	Revision    uint64    `json:"revision,string"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type regionalAuthRuntime struct {
	cfg           RegionalAuthRuntimeConfig
	codec         *regional.Codec
	replica       *regional.Replica
	authAuthority RegionalAuthAuthority
	mu            sync.RWMutex
	wire          []byte
	status        regionalAuthStatus
	cancel        context.CancelFunc
	done          chan struct{}
	server        *http.Server
	listenerAddr  string
	transport     *http.Transport
	stateLock     *statelock.Lock
	stopOnce      sync.Once
}

func startRegionalAuthRuntime(cfg *config.Config, authority RegionalAuthAuthority) (*regionalAuthRuntime, error) {
	c, err := readRegionalAuthConfig(cfg.Runtime.RegionalAuthFile)
	if err != nil {
		return nil, err
	}
	kind := regional.SnapshotAuth
	validate := RegionalAuthValidator(c.AuthUserIDs)
	codec, err := regional.NewCodec(c.Keys)
	if err != nil {
		return nil, err
	}
	cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
	if err != nil {
		return nil, errors.New("cannot load regional TLS identity")
	}
	ca, err := os.ReadFile(c.CAFile)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		return nil, errors.New("cannot load regional TLS CA")
	}
	r := &regionalAuthRuntime{cfg: c, codec: codec, authAuthority: authority, done: make(chan struct{}), status: regionalAuthStatus{Mode: c.Mode}}
	r.transport = &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, Certificates: []tls.Certificate{cert}, VerifyConnection: func(state tls.ConnectionState) error {
		return verifyCertificatePin(state.PeerCertificates, c.TrustedServerCertSHA256)
	}}}
	if c.Mode == "subscriber" {
		r.stateLock = statelock.New(c.StateFile + ".lock")
		locked, lockErr := r.stateLock.TryLock()
		if lockErr != nil || !locked {
			return nil, errors.New("regional subscriber state already owned or inaccessible")
		}
		r.replica, err = regional.OpenReplica(c.StateFile, c.Policy, kind, codec, validate, c.Bootstrap)
		if err != nil {
			_ = r.stateLock.Unlock()
			return nil, err
		}
	} else {
		if authority == nil {
			return nil, errors.New("regional publisher authority required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		wire, loadErr := authority.Restore(ctx, c.Policy.RegionID, c.Bootstrap)
		cancel()
		if loadErr != nil {
			return nil, errors.New("cannot restore regional publisher")
		}
		if len(wire) > 0 {
			// Keep expired state for observability; it is never served. The durable DB
			// revision remains authoritative even if assignments change on restart.
			snapshot, openErr := codec.Open(wire)
			if openErr != nil || snapshot.Validate(c.Policy, kind, 0, snapshot.IssuedAt) != nil {
				return nil, errors.New("invalid regional publisher state")
			}
			if err := validate(snapshot.Payload); err != nil {
				return nil, errors.New("persisted publisher snapshot outside regional assignment")
			}
			r.wire = wire
		}
	}
	listener, err := net.Listen("tcp", c.Listen)
	if err != nil {
		if r.stateLock != nil {
			_ = r.stateLock.Unlock()
		}
		return nil, errors.New("cannot bind regional listener")
	}
	r.listenerAddr = listener.Addr().String()
	mux := http.NewServeMux()
	route := "/internal/regional/" + string(kind)
	mux.HandleFunc("GET "+route+"/status", r.serveStatus)
	if c.Mode == "publisher" {
		mux.HandleFunc("GET "+route, r.serveSnapshot)
	}
	r.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, ClientCAs: roots, ClientAuth: tls.RequireAndVerifyClientCert, VerifyConnection: func(state tls.ConnectionState) error {
		return verifyAnyCertificatePin(state.PeerCertificates, c.TrustedClientCertSHA256)
	}}}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	go func() {
		if err := r.server.Serve(tls.NewListener(listener, r.server.TLSConfig)); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("regional snapshot listener stopped", "kind", kind)
			cancel()
		}
	}()
	go r.run(ctx)
	return r, nil
}

func (r *regionalAuthRuntime) tick(ctx context.Context) error {
	if r.replica != nil {
		return r.replica.Pull(ctx, r.cfg.Endpoint, r.transport)
	}
	wire, err := r.authAuthority.Publish(ctx, r.cfg.Policy.RegionID, func(ctx context.Context, revision uint64, source RegionalAuthSource) ([]byte, error) {
		payload, err := ExportRegionalAuth(ctx, source, r.cfg.AuthUserIDs, r.cfg.AuthLookupKey)
		if err != nil {
			return nil, err
		}
		return r.sealSnapshot(payload, revision)
	})
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.wire = wire
	r.mu.Unlock()
	return nil
}
func (r *regionalAuthRuntime) sealSnapshot(payload []byte, revision uint64) ([]byte, error) {
	sum := sha256.Sum256(payload)
	now := time.Now()
	snapshot := regional.Snapshot{SchemaVersion: regional.SchemaVersion, RegionID: r.cfg.Policy.RegionID, Kind: regional.SnapshotAuth, Revision: revision, IssuedAt: now, ExpiresAt: now.Add(time.Duration(r.cfg.LifetimeSeconds) * time.Second), Payload: payload, PayloadSHA256: hex.EncodeToString(sum[:])}
	if err := snapshot.Validate(r.cfg.Policy, regional.SnapshotAuth, 0, now); err != nil {
		return nil, err
	}
	return r.codec.Seal(r.cfg.KeyID, snapshot)
}
func (r *regionalAuthRuntime) run(ctx context.Context) {
	defer close(r.done)
	interval := time.Duration(r.cfg.IntervalSeconds) * time.Second
	delay := interval
	for {
		attempt, cancel := context.WithTimeout(ctx, 15*time.Second)
		err := r.tick(attempt)
		cancel()
		r.mu.Lock()
		r.status.Attempts++
		if err != nil {
			r.status.Failures++
		} else {
			r.status.LastSuccess = time.Now()
		}
		r.mu.Unlock()
		if err != nil {
			delay = min(delay*2, 5*time.Minute)
			slog.Warn("regional snapshot synchronization failed", "kind", regional.SnapshotAuth, "mode", r.cfg.Mode, "region", r.cfg.Policy.RegionID)
		} else {
			delay = interval
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
func (r *regionalAuthRuntime) snapshot() (regional.Snapshot, []byte, error) {
	if r.replica != nil {
		s, err := r.replica.Current()
		return s, nil, err
	}
	r.mu.RLock()
	wire := append([]byte(nil), r.wire...)
	r.mu.RUnlock()
	s, err := r.codec.Open(wire)
	if err == nil {
		err = s.Validate(r.cfg.Policy, regional.SnapshotAuth, 0, time.Now())
	}
	return s, wire, err
}
func (r *regionalAuthRuntime) serveSnapshot(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	_, wire, err := r.snapshot()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(wire)
}
func (r *regionalAuthRuntime) serveStatus(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	r.mu.RLock()
	status := r.status
	r.mu.RUnlock()
	s, _, err := r.snapshot()
	status.Ready = err == nil
	status.Revision = s.Revision
	status.ExpiresAt = s.ExpiresAt
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	_ = json.NewEncoder(w).Encode(status)
}
func (r *regionalAuthRuntime) stop() {
	if r == nil {
		return
	}
	r.stopOnce.Do(func() {
		r.cancel()
		_ = r.server.Close()
		<-r.done
		r.transport.CloseIdleConnections()
		if r.stateLock != nil {
			_ = r.stateLock.Unlock()
		}
	})
}

// StopRegionalAuth releases the transport and the regional snapshot state lock.
func (s *APIKeyService) StopRegionalAuth() {
	if s != nil {
		s.regionalAuthRuntime.stop()
	}
}
