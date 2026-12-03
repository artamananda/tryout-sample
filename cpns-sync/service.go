package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

const maxSourceBytes = 300 << 20 // refuse anything absurdly large

// retryAfterFailure keeps a failing BKN from being asked again on every visit.
const retryAfterFailure = 10 * time.Minute

// snapshotStore is what the service needs from the database (Store, or a fake in tests).
type snapshotStore interface {
	Load(ctx context.Context) ([]byte, time.Time, error)
	Save(ctx context.Context, version string, rows int, fetchedAt time.Time, payload []byte) error
}

// served is the ready-to-send form of one snapshot.
type served struct {
	snapshot    *cpnsSnapshot
	version     string
	fetchedAt   time.Time
	dataJSON    []byte // CPNSData, plain
	dataGzip    []byte // CPNSData, gzip
	summaryJSON []byte
	summary     CPNSSummary
}

// Status is shown in the CMS.
type Status struct {
	Ready          bool       `json:"ready"`
	Version        string     `json:"version"`
	FetchedAt      *time.Time `json:"fetched_at"`
	TotalFormasi   int        `json:"total_formasi"`
	TotalKebutuhan int        `json:"total_kebutuhan"`
	DataBytes      int        `json:"data_bytes"`
	DataGzipBytes  int        `json:"data_gzip_bytes"`
	Refreshing     bool       `json:"refreshing"`
	LastAttemptAt  *time.Time `json:"last_attempt_at"`
	LastError      string     `json:"last_error"`
	SourceURL      string     `json:"source_url"`
}

// HTTPError carries a status code to the client.
type HTTPError struct {
	Code    int
	Message string
}

func (e HTTPError) Error() string { return e.Message }

// Service downloads the SSCASN list, turns it into the compact form the web
// keeps in IndexedDB, and serves it from memory.
type Service struct {
	Store     snapshotStore
	SourceURL string
	Interval  time.Duration
	Client    *http.Client
	Now       func() time.Time

	mu          sync.RWMutex
	current     *served
	refreshMu   sync.Mutex
	refreshing  bool
	lastAttempt time.Time
	lastError   string
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func gzipBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(data); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gunzipBytes(data []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}

// serve prepares a snapshot for sending. The version is a hash of the data
// only (not the fetch time), so an unchanged list keeps its version and
// browsers do not download it again.
func serve(snap *cpnsSnapshot, fetchedAt time.Time) (*served, CPNSSummary, error) {
	snap.Data.Version = ""
	content, err := marshalNoEscape(snap.Data)
	if err != nil {
		return nil, CPNSSummary{}, err
	}
	sum := sha256.Sum256(content)
	snap.Data.Version = hex.EncodeToString(sum[:])[:16]
	dataJSON, err := marshalNoEscape(snap.Data)
	if err != nil {
		return nil, CPNSSummary{}, err
	}
	dataGzip, err := gzipBytes(dataJSON)
	if err != nil {
		return nil, CPNSSummary{}, err
	}
	summary := summarize(&snap.Data)
	summary.FetchedAt = fetchedAt.UTC().Format(time.RFC3339)
	summaryJSON, err := marshalNoEscape(summary)
	if err != nil {
		return nil, CPNSSummary{}, err
	}
	return &served{snapshot: snap, version: snap.Data.Version, fetchedAt: fetchedAt, dataJSON: dataJSON, dataGzip: dataGzip, summaryJSON: summaryJSON, summary: summary}, summary, nil
}

// Load reads the saved snapshot from the database (at start-up).
func (s *Service) Load(ctx context.Context) error {
	payload, fetchedAt, err := s.Store.Load(ctx)
	if err != nil || payload == nil {
		return err
	}
	raw, err := gunzipBytes(payload)
	if err != nil {
		return err
	}
	var snap cpnsSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	current, _, err := serve(&snap, fetchedAt)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.current = current
	s.mu.Unlock()
	return nil
}

// Stale reports whether the data is missing or older than the refresh interval.
func (s *Service) Stale() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current == nil || s.now().Sub(s.current.fetchedAt) > s.Interval
}

// RefreshInBackground starts a refresh unless one is running or one failed
// moments ago.
func (s *Service) RefreshInBackground() {
	s.mu.RLock()
	recentFailure := s.lastError != "" && s.now().Sub(s.lastAttempt) < retryAfterFailure
	s.mu.RUnlock()
	if recentFailure {
		return
	}
	go func() {
		if _, err := s.Refresh(context.Background()); err != nil && !errors.Is(err, errBusy) {
			log.Printf("refresh failed: %v", err)
		}
	}()
}

var errBusy = errors.New("data formasi sedang diperbarui")

// Refresh downloads the source, rebuilds the snapshot and saves it. On any
// failure the previous data stays in use.
func (s *Service) Refresh(ctx context.Context) (Status, error) {
	if !s.refreshMu.TryLock() {
		return s.Status(), errBusy
	}
	defer s.refreshMu.Unlock()
	s.mu.Lock()
	s.refreshing, s.lastAttempt = true, s.now()
	s.mu.Unlock()

	started := time.Now()
	err := s.refresh(ctx)

	s.mu.Lock()
	s.refreshing = false
	if err != nil {
		s.lastError = err.Error()
	} else {
		s.lastError = ""
	}
	s.mu.Unlock()
	if err == nil {
		st := s.Status()
		log.Printf("refreshed: %d formasi, version %s, %d KB gzip, in %s", st.TotalFormasi, st.Version, st.DataGzipBytes/1024, time.Since(started).Round(time.Millisecond))
	}
	return s.Status(), err
}

func (s *Service) refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.SourceURL, nil)
	if err != nil {
		return err
	}
	// The SSCASN API answers requests that come from its own portal.
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", "https://sscasn.bkn.go.id/")
	req.Header.Set("Origin", "https://sscasn.bkn.go.id")
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Minute}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal menghubungi BKN: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("BKN menjawab status %d", resp.StatusCode)
	}
	snap, err := buildSnapshot(io.LimitReader(resp.Body, maxSourceBytes))
	if err != nil {
		return err
	}
	fetchedAt := s.now()
	current, _, err := serve(snap, fetchedAt)
	if err != nil {
		return err
	}
	raw, err := marshalNoEscape(snap)
	if err != nil {
		return err
	}
	payload, err := gzipBytes(raw)
	if err != nil {
		return err
	}
	if err := s.Store.Save(ctx, current.version, len(snap.Data.Rows), fetchedAt, payload); err != nil {
		// Still serve the fresh data; it is saved again on the next refresh.
		log.Printf("saving snapshot failed: %v", err)
	}
	s.mu.Lock()
	s.current = current
	s.mu.Unlock()
	return nil
}

func (s *Service) ready() (*served, error) {
	s.mu.RLock()
	current := s.current
	s.mu.RUnlock()
	if current == nil {
		s.RefreshInBackground()
		return nil, HTTPError{http.StatusServiceUnavailable, "data formasi sedang disiapkan, coba lagi sebentar lagi"}
	}
	if s.Stale() {
		s.RefreshInBackground() // keep serving the current copy meanwhile
	}
	return current, nil
}

// Meta is the tiny check browsers make to see if their copy is current.
func (s *Service) Meta() (map[string]interface{}, error) {
	current, err := s.ready()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"version":         current.version,
		"fetched_at":      current.fetchedAt.UTC().Format(time.RFC3339),
		"total_formasi":   current.summary.TotalFormasi,
		"total_kebutuhan": current.summary.TotalKebutuhan,
		"data_bytes":      len(current.dataGzip),
	}, nil
}

// Summary returns the landing-page overview as JSON.
func (s *Service) Summary() ([]byte, error) {
	current, err := s.ready()
	if err != nil {
		return nil, err
	}
	return current.summaryJSON, nil
}

// Data returns the compact list (plain and gzip) and its version.
func (s *Service) Data() (plain []byte, gz []byte, version string, err error) {
	current, err := s.ready()
	if err != nil {
		return nil, nil, "", err
	}
	return current.dataJSON, current.dataGzip, current.version, nil
}

// DetailResponse is one formation, opened.
type DetailResponse struct {
	CPNSDetail
	Persyaratan []Requirement `json:"persyaratan"`
}

type Requirement struct {
	Nama  string `json:"nama"`
	Wajib bool   `json:"wajib"`
}

// ErrVersion means the browser's copy is older than the server's.
var ErrVersion = errors.New("versi data formasi sudah berubah")

// Detail returns the formation at position index of the given version.
func (s *Service) Detail(index int, version string) (DetailResponse, error) {
	current, err := s.ready()
	if err != nil {
		return DetailResponse{}, err
	}
	if version != "" && version != current.version {
		return DetailResponse{}, ErrVersion
	}
	details := current.snapshot.Details
	if index < 0 || index >= len(details) {
		return DetailResponse{}, HTTPError{http.StatusNotFound, "formasi tidak ditemukan"}
	}
	detail := details[index]
	out := DetailResponse{CPNSDetail: detail, Persyaratan: []Requirement{}}
	names := current.snapshot.Data.Dict.Persyaratan
	for _, id := range detail.Persyaratan {
		wajib := id >= 0
		if !wajib {
			id = -id - 1
		}
		if id < len(names) {
			out.Persyaratan = append(out.Persyaratan, Requirement{Nama: names[id], Wajib: wajib})
		}
	}
	return out, nil
}

// Status reports the cache state for the CMS.
func (s *Service) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	status := Status{Refreshing: s.refreshing, LastError: s.lastError, SourceURL: s.SourceURL}
	if !s.lastAttempt.IsZero() {
		at := s.lastAttempt
		status.LastAttemptAt = &at
	}
	if s.current != nil {
		at := s.current.fetchedAt
		status.Ready, status.Version, status.FetchedAt = true, s.current.version, &at
		status.TotalFormasi, status.TotalKebutuhan = s.current.summary.TotalFormasi, s.current.summary.TotalKebutuhan
		status.DataBytes, status.DataGzipBytes = len(s.current.dataJSON), len(s.current.dataGzip)
	}
	return status
}
