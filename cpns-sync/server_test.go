package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	mu        sync.Mutex
	payload   []byte
	fetchedAt time.Time
	saves     int
}

func (m *memStore) Load(context.Context) ([]byte, time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.payload, m.fetchedAt, nil
}

func (m *memStore) Save(_ context.Context, _ string, _ int, fetchedAt time.Time, payload []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.payload, m.fetchedAt = payload, fetchedAt
	m.saves++
	return nil
}

func (m *memStore) Ping(context.Context) error { return nil }

// fakeBKN serves a small SSCASN-shaped list; jumlah of the first row and the
// availability can be changed by the test.
type fakeBKN struct {
	mu     sync.Mutex
	first  int
	down   bool
	hits   int
	origin string
}

func (f *fakeBKN) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hits++
	f.origin = r.Header.Get("Origin")
	if f.down {
		http.Error(w, "down", http.StatusBadGateway)
		return
	}
	rows := []string{}
	for i := 0; i < 5; i++ {
		jumlah := 2
		if i == 0 {
			jumlah = f.first
		}
		rows = append(rows, fmt.Sprintf(`{"id":"id-%d","nama_event":"Seleksi CASN Nasional 2026","instansi":"Kementerian Kesehatan","jenis_formasi":"UMUM",
"jabatan_kode":"JP%d","nama_jabatan":"PERAWAT AHLI PERTAMA","group_pendidikan":"S-1/Sarjana | Profesi","nama_pendidikan":"S-1 KEPERAWATAN | PROFESI NERS",
"lokasi_formasi":"Kementerian Kesehatan | Ditjen | PUSKESMAS BONE KAB. MUNA","is_disabilitas":"1","jumlah":%d,"usia_min":18,"usia_max":35,
"jobdesc":"Merawat pasien","penghasilan_min":5000000,"penghasilan_max":8000000,"is_butuh_str":1,
"persyaratan":[{"nama":"Surat lamaran","mandatory":1},{"nama":"Sertifikat","mandatory":0}]}`, i, i, jumlah))
	}
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"status":200,"error":false,"message":"success","data":[`+strings.Join(rows, ",")+`]}`)
}

func token(t *testing.T, secret, role string) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": "u1", "roles": role, "exp": time.Now().Add(time.Hour).Unix()})
	signed, err := tok.SignedString([]byte(secret))
	require.NoError(t, err)
	return signed
}

func call(t *testing.T, h http.Handler, method, path string, headers map[string]string) (*httptest.ResponseRecorder, map[string]interface{}) {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var body map[string]interface{}
	if rec.Header().Get("Content-Encoding") == "" {
		json.Unmarshal(rec.Body.Bytes(), &body)
	}
	return rec, body
}

func waitReady(t *testing.T, s *Service) {
	for i := 0; i < 200; i++ {
		if s.Status().Ready && !s.Status().Refreshing {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never ready")
}

func TestServer(t *testing.T) {
	bkn := &fakeBKN{first: 3}
	source := httptest.NewServer(bkn)
	defer source.Close()
	store := &memStore{}
	secret := "verify-secret"
	service := &Service{Store: store, SourceURL: source.URL, Interval: time.Hour}
	h := (&Server{Service: service, Store: store, Config: Config{JWTSecret: secret, AllowedOrigins: []string{"https://terasbelajarasik.web.id"}}}).Handler()

	// Nothing yet: 503 and a background fetch.
	rec, _ := call(t, h, "GET", "/v1/api/public/cpns-2026/meta", nil)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	waitReady(t, service)
	assert.Equal(t, "https://sscasn.bkn.go.id", bkn.origin, "asks BKN as its portal does")

	rec, body := call(t, h, "GET", "/v1/api/public/cpns-2026/meta", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	meta := body["payload"].(map[string]interface{})
	v1 := meta["version"].(string)
	assert.EqualValues(t, 5, meta["total_formasi"])
	assert.EqualValues(t, 11, meta["total_kebutuhan"])

	rec, body = call(t, h, "GET", "/v1/api/public/cpns-2026/summary", nil)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Kementerian Kesehatan", body["payload"].(map[string]interface{})["instansi"].([]interface{})[0].(map[string]interface{})["label"])

	// Compact list: gzip, ETag, 304.
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/data", map[string]string{"Accept-Encoding": "gzip"})
	assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
	assert.Equal(t, `"`+v1+`"`, rec.Header().Get("ETag"))
	zr, err := gzip.NewReader(rec.Body)
	require.NoError(t, err)
	var data CPNSData
	require.NoError(t, json.NewDecoder(zr).Decode(&data))
	assert.Len(t, data.Rows, 5)
	assert.Equal(t, v1, data.Version)
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/data", map[string]string{"If-None-Match": `"` + v1 + `"`})
	assert.Equal(t, http.StatusNotModified, rec.Code)

	// Details and version checks.
	rec, body = call(t, h, "GET", "/v1/api/public/cpns-2026/formasi/0?v="+v1, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	detail := body["payload"].(map[string]interface{})
	assert.Equal(t, "Merawat pasien", detail["jobdesc"])
	assert.Len(t, detail["persyaratan"], 2)
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/formasi/0?v=old", nil)
	assert.Equal(t, http.StatusConflict, rec.Code)
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/formasi/99", nil)
	assert.Equal(t, http.StatusNotFound, rec.Code)

	// CORS: allowed origin echoed, others not; preflight answers.
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/meta", map[string]string{"Origin": "https://terasbelajarasik.web.id"})
	assert.Equal(t, "https://terasbelajarasik.web.id", rec.Header().Get("Access-Control-Allow-Origin"))
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/meta", map[string]string{"Origin": "https://evil.example"})
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	rec, _ = call(t, h, "OPTIONS", "/v1/api/admin/cpns-2026/refresh", map[string]string{"Origin": "https://terasbelajarasik.web.id"})
	assert.Equal(t, http.StatusNoContent, rec.Code)

	// Admin endpoints: TELISIK admin tokens only.
	rec, _ = call(t, h, "GET", "/v1/api/admin/cpns-2026/status", nil)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	rec, _ = call(t, h, "GET", "/v1/api/admin/cpns-2026/status", map[string]string{"Authorization": "Bearer " + token(t, "wrong", "admin")})
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	rec, _ = call(t, h, "POST", "/v1/api/admin/cpns-2026/refresh", map[string]string{"Authorization": "Bearer " + token(t, secret, "user")})
	assert.Equal(t, http.StatusForbidden, rec.Code)
	admin := map[string]string{"Authorization": "Bearer " + token(t, secret, "admin")}
	rec, body = call(t, h, "GET", "/v1/api/admin/cpns-2026/status", admin)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, true, body["payload"].(map[string]interface{})["ready"])

	// Unchanged data keeps its version; changed data gets a new one.
	rec, body = call(t, h, "POST", "/v1/api/admin/cpns-2026/refresh", admin)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, v1, body["payload"].(map[string]interface{})["version"])
	bkn.mu.Lock()
	bkn.first = 10
	bkn.mu.Unlock()
	rec, body = call(t, h, "POST", "/v1/api/admin/cpns-2026/refresh", admin)
	require.Equal(t, http.StatusOK, rec.Code)
	v2 := body["payload"].(map[string]interface{})["version"].(string)
	assert.NotEqual(t, v1, v2)
	rec, _ = call(t, h, "GET", "/v1/api/public/cpns-2026/formasi/0?v="+v1, nil)
	assert.Equal(t, http.StatusConflict, rec.Code, "old copies are told to re-sync")

	// BKN down: refresh fails clearly, the last good data stays.
	bkn.mu.Lock()
	bkn.down = true
	bkn.mu.Unlock()
	rec, _ = call(t, h, "POST", "/v1/api/admin/cpns-2026/refresh", admin)
	assert.Equal(t, http.StatusBadGateway, rec.Code)
	rec, body = call(t, h, "GET", "/v1/api/public/cpns-2026/meta", nil)
	assert.Equal(t, v2, body["payload"].(map[string]interface{})["version"])
	assert.NotEmpty(t, service.Status().LastError)

	// After a failure, visits do not hammer BKN.
	service.mu.Lock()
	service.current.fetchedAt = time.Now().Add(-2 * time.Hour) // stale
	service.mu.Unlock()
	bkn.mu.Lock()
	before := bkn.hits
	bkn.mu.Unlock()
	for i := 0; i < 5; i++ {
		call(t, h, "GET", "/v1/api/public/cpns-2026/meta", nil)
	}
	time.Sleep(50 * time.Millisecond)
	bkn.mu.Lock()
	assert.Equal(t, before, bkn.hits, "no retry within the back-off")
	bkn.mu.Unlock()

	// A restart serves the saved copy at once.
	restarted := &Service{Store: store, SourceURL: source.URL, Interval: time.Hour}
	require.NoError(t, restarted.Load(context.Background()))
	assert.Equal(t, v2, restarted.Status().Version)

	rec, _ = call(t, h, "GET", "/healthz", nil)
	assert.Equal(t, http.StatusOK, rec.Code)
}
