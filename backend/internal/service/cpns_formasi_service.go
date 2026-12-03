package service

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

	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DefaultCPNSFormasiURL is the SSCASN list of every formation of the 2026
// national CASN selection.
const DefaultCPNSFormasiURL = "https://api-rekrutmen.bkn.go.id/portal/api/spf/01a1f6d0-b9de-7098-8ffc-ea929f5ad285"

const (
	cpnsCacheKey        = "cpns-2026"
	cpnsMaxSourceBytes  = 300 << 20 // refuse anything absurdly large
	cpnsRefreshInterval = 6 * time.Hour
)

// cpnsCacheRow is the persisted snapshot (table cpns_formasi_cache).
type cpnsCacheRow struct {
	CacheKey  string    `gorm:"primaryKey;column:cache_key"`
	Version   string    `gorm:"column:version"`
	RowCount  int       `gorm:"column:row_count"`
	FetchedAt time.Time `gorm:"column:fetched_at"`
	Payload   []byte    `gorm:"column:payload"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (cpnsCacheRow) TableName() string { return "cpns_formasi_cache" }

// cpnsServed is the ready-to-send form of one snapshot.
type cpnsServed struct {
	snapshot    *cpnsSnapshot
	version     string
	fetchedAt   time.Time
	dataJSON    []byte // CPNSData, plain
	dataGzip    []byte // CPNSData, gzip
	summaryJSON []byte
}

// CPNSStatus is shown in the CMS.
type CPNSStatus struct {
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

// CPNSFormasiService keeps the SSCASN formation list ready for the web: it
// downloads the heavy source at most every few hours, serves a compact copy
// from memory, and keeps the last good copy in the database so a restart or a
// BKN outage never empties the page.
type CPNSFormasiService struct {
	DB        *gorm.DB
	SourceURL string
	Client    *http.Client
	Now       func() time.Time

	mu          sync.RWMutex
	current     *cpnsServed
	summary     CPNSSummary
	refreshMu   sync.Mutex
	refreshing  bool
	lastAttempt time.Time
	lastError   string
}

func (service *CPNSFormasiService) now() time.Time {
	if service.Now != nil {
		return service.Now()
	}
	return time.Now()
}

func (service *CPNSFormasiService) sourceURL() string {
	if service.SourceURL != "" {
		return service.SourceURL
	}
	return DefaultCPNSFormasiURL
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
func serve(snap *cpnsSnapshot, fetchedAt time.Time) (*cpnsServed, CPNSSummary, error) {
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
	return &cpnsServed{snapshot: snap, version: snap.Data.Version, fetchedAt: fetchedAt, dataJSON: dataJSON, dataGzip: dataGzip, summaryJSON: summaryJSON}, summary, nil
}

func (service *CPNSFormasiService) use(served *cpnsServed, summary CPNSSummary) {
	service.mu.Lock()
	service.current, service.summary = served, summary
	service.mu.Unlock()
}

// Load reads the last saved snapshot from the database (at start-up).
func (service *CPNSFormasiService) Load(ctx context.Context) error {
	var row cpnsCacheRow
	err := service.DB.WithContext(ctx).Where("cache_key = ?", cpnsCacheKey).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	raw, err := gunzipBytes(row.Payload)
	if err != nil {
		return err
	}
	var snap cpnsSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	served, summary, err := serve(&snap, row.FetchedAt)
	if err != nil {
		return err
	}
	service.use(served, summary)
	return nil
}

// Stale reports whether the data is missing or older than the refresh interval.
func (service *CPNSFormasiService) Stale() bool {
	service.mu.RLock()
	defer service.mu.RUnlock()
	return service.current == nil || service.now().Sub(service.current.fetchedAt) > cpnsRefreshInterval
}

// RefreshInBackground starts a refresh unless one is running.
func (service *CPNSFormasiService) RefreshInBackground() {
	go func() {
		if _, err := service.Refresh(context.Background()); err != nil && !errors.Is(err, errCPNSBusy) {
			log.Printf("cpns formasi refresh failed: %v", err)
		}
	}()
}

var errCPNSBusy = errors.New("data formasi sedang diperbarui")

// Refresh downloads the source, rebuilds the snapshot and saves it. On any
// failure the previous data stays in use.
func (service *CPNSFormasiService) Refresh(ctx context.Context) (CPNSStatus, error) {
	if !service.refreshMu.TryLock() {
		return service.Status(), errCPNSBusy
	}
	defer service.refreshMu.Unlock()
	service.mu.Lock()
	service.refreshing, service.lastAttempt = true, service.now()
	service.mu.Unlock()

	err := service.refresh(ctx)

	service.mu.Lock()
	service.refreshing = false
	if err != nil {
		service.lastError = err.Error()
	} else {
		service.lastError = ""
	}
	service.mu.Unlock()
	return service.Status(), err
}

func (service *CPNSFormasiService) refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.sourceURL(), nil)
	if err != nil {
		return err
	}
	// The SSCASN API answers requests that come from its own portal.
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", "https://sscasn.bkn.go.id/")
	req.Header.Set("Origin", "https://sscasn.bkn.go.id")
	client := service.Client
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
	snap, err := buildSnapshot(io.LimitReader(resp.Body, cpnsMaxSourceBytes))
	if err != nil {
		return err
	}
	fetchedAt := service.now()
	served, summary, err := serve(snap, fetchedAt)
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
	row := cpnsCacheRow{CacheKey: cpnsCacheKey, Version: served.version, RowCount: len(snap.Data.Rows), FetchedAt: fetchedAt, Payload: payload, UpdatedAt: fetchedAt}
	if err := service.DB.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error; err != nil {
		// Still serve the fresh data; it is saved again on the next refresh.
		log.Printf("cpns formasi: saving cache failed: %v", err)
	}
	service.use(served, summary)
	log.Printf("cpns formasi refreshed: %d formasi, version %s, %d KB gzip", len(snap.Data.Rows), served.version, len(served.dataGzip)/1024)
	return nil
}

func (service *CPNSFormasiService) ready() (*cpnsServed, error) {
	service.mu.RLock()
	current := service.current
	service.mu.RUnlock()
	if current == nil {
		service.RefreshInBackground()
		return nil, fiber.NewError(fiber.StatusServiceUnavailable, "data formasi sedang disiapkan, coba lagi sebentar lagi")
	}
	if service.Stale() {
		service.RefreshInBackground() // keep serving the current copy meanwhile
	}
	return current, nil
}

// Meta is the tiny check browsers make to see if their copy is current.
func (service *CPNSFormasiService) Meta() (map[string]interface{}, error) {
	current, err := service.ready()
	if err != nil {
		return nil, err
	}
	service.mu.RLock()
	summary := service.summary
	service.mu.RUnlock()
	return map[string]interface{}{
		"version":         current.version,
		"fetched_at":      current.fetchedAt.UTC().Format(time.RFC3339),
		"total_formasi":   summary.TotalFormasi,
		"total_kebutuhan": summary.TotalKebutuhan,
		"data_bytes":      len(current.dataGzip),
	}, nil
}

// Summary returns the landing-page overview as JSON.
func (service *CPNSFormasiService) Summary() ([]byte, error) {
	current, err := service.ready()
	if err != nil {
		return nil, err
	}
	return current.summaryJSON, nil
}

// Data returns the compact list (plain and gzip) and its version.
func (service *CPNSFormasiService) Data() (plain []byte, gz []byte, version string, err error) {
	current, err := service.ready()
	if err != nil {
		return nil, nil, "", err
	}
	return current.dataJSON, current.dataGzip, current.version, nil
}

// CPNSDetailResponse is one formation, opened.
type CPNSDetailResponse struct {
	CPNSDetail
	Persyaratan []CPNSRequirement `json:"persyaratan"`
}

type CPNSRequirement struct {
	Nama  string `json:"nama"`
	Wajib bool   `json:"wajib"`
}

// ErrCPNSVersion means the browser's copy is older than the server's.
var ErrCPNSVersion = errors.New("versi data formasi sudah berubah")

// Detail returns the formation at position index of the given version.
func (service *CPNSFormasiService) Detail(index int, version string) (CPNSDetailResponse, error) {
	current, err := service.ready()
	if err != nil {
		return CPNSDetailResponse{}, err
	}
	if version != "" && version != current.version {
		return CPNSDetailResponse{}, ErrCPNSVersion
	}
	details := current.snapshot.Details
	if index < 0 || index >= len(details) {
		return CPNSDetailResponse{}, exception.NotFoundError{Message: "formasi tidak ditemukan"}
	}
	detail := details[index]
	out := CPNSDetailResponse{CPNSDetail: detail, Persyaratan: []CPNSRequirement{}}
	names := current.snapshot.Data.Dict.Persyaratan
	for _, id := range detail.Persyaratan {
		wajib := id >= 0
		if !wajib {
			id = -id - 1
		}
		if id < len(names) {
			out.Persyaratan = append(out.Persyaratan, CPNSRequirement{Nama: names[id], Wajib: wajib})
		}
	}
	return out, nil
}

// Status reports the cache state for the CMS.
func (service *CPNSFormasiService) Status() CPNSStatus {
	service.mu.RLock()
	defer service.mu.RUnlock()
	status := CPNSStatus{Refreshing: service.refreshing, LastError: service.lastError, SourceURL: service.sourceURL()}
	if !service.lastAttempt.IsZero() {
		at := service.lastAttempt
		status.LastAttemptAt = &at
	}
	if service.current != nil {
		at := service.current.fetchedAt
		status.Ready, status.Version, status.FetchedAt = true, service.current.version, &at
		status.TotalFormasi, status.TotalKebutuhan = service.summary.TotalFormasi, service.summary.TotalKebutuhan
		status.DataBytes, status.DataGzipBytes = len(service.current.dataJSON), len(service.current.dataGzip)
	}
	return status
}
