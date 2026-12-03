package service

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCPNSPlace(t *testing.T) {
	loc := getLocator()
	name := func(p, w int) string {
		if p < 0 {
			return "-|" + loc.wilayah[w]
		}
		return loc.provinsi[p] + "|" + loc.wilayah[w]
	}
	cases := map[string]string{
		"Kementerian Kesehatan | Ditjen | Sekretariat | PUSKESMAS BONE KAB. MUNA":                                "Sulawesi Tenggara|Sulawesi",
		"Kementerian Kesehatan | Ditjen | Sekretariat | PUSKESMAS\tSUKASARI KAB. SUMEDANG":                       "Jawa Barat|Jawa, Bali & Nusa Tenggara",
		"Kementerian Kehutanan | Ditjen Gakkum | Balai Penegakan Hukum Kehutanan Wilayah Maluku dan Papua":       "-|Maluku & Papua",
		"Kementerian Kehutanan | Ditjen | Balai Penegakan Hukum Kehutanan Wilayah Jawa, Bali, dan Nusa Tenggara": "-|Jawa, Bali & Nusa Tenggara",
		"Kementerian Agama | UIN Sultan Syarif Kasim Riau | Fakultas Sains dan Teknologi":                        "Riau|Sumatera",
		"Kementerian Agama | UIN Salatiga | Fakultas Ushuluddin":                                                 "Jawa Tengah|Jawa, Bali & Nusa Tenggara",
		"Kementerian Kesehatan | Ditjen | Rumah Sakit Umum Pusat Fatmawati Jakarta":                              "DKI Jakarta|Jawa, Bali & Nusa Tenggara",
		"Kementerian Kesehatan | Ditjen | PUSKESMAS SAWA KAB. MIMIKA":                                            "Papua Tengah|Maluku & Papua",
		"Kementerian Kehutanan | Ditjen KSDAE | Balai Besar Taman Nasional Kerinci Seblat | Bidang Wilayah II":   "Jambi|Sumatera",
		"Badan Pengawasan Keuangan dan Pembangunan":                                                              "-|Pusat / lintas wilayah",
	}
	for lokasi, want := range cases {
		assert.Equal(t, want, name(loc.place(lokasi)), lokasi)
	}
}

// Uses a saved SSCASN response when CPNS_SAMPLE_FILE points to one.
func TestCPNSBuildSnapshotSample(t *testing.T) {
	path := os.Getenv("CPNS_SAMPLE_FILE")
	if path == "" {
		t.Skip("CPNS_SAMPLE_FILE not set")
	}
	file, err := os.Open(path)
	require.NoError(t, err)
	defer file.Close()
	start := time.Now()
	snap, err := buildSnapshot(file)
	require.NoError(t, err)
	built := time.Since(start)
	served, summary, err := serve(snap, time.Now())
	require.NoError(t, err)
	t.Logf("built in %s; %d rows; data %d KB, gzip %d KB, summary %d KB; version %s",
		built, len(snap.Data.Rows), len(served.dataJSON)/1024, len(served.dataGzip)/1024, len(served.summaryJSON)/1024, served.version)
	t.Logf("kebutuhan %d, instansi %d, jabatan %d, jurusan %d, unit %d, syarat %d, khusus %d",
		summary.TotalKebutuhan, summary.TotalInstansi, summary.TotalJabatan, summary.TotalJurusan, len(snap.Data.Dict.Unit), len(snap.Data.Dict.Persyaratan), summary.FormasiKhusus)
	for _, w := range summary.Wilayah {
		t.Logf("wilayah %-28s %6d", w.Label, w.Jumlah)
	}
	located := 0
	for _, row := range snap.Data.Rows {
		if asInt(row[cpnsColProvinsi]) >= 0 {
			located += asInt(row[cpnsColJumlah])
		}
	}
	t.Logf("provinsi terdeteksi: %.1f%% kebutuhan", 100*float64(located)/float64(summary.TotalKebutuhan))
	assert.Equal(t, len(snap.Data.Rows), len(snap.Details))
	assert.Greater(t, summary.TotalKebutuhan, 0)

	// Same data, same version (unchanged lists are not downloaded again).
	again, _, err := serve(snap, time.Now().Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, served.version, again.version)
	assert.False(t, strings.Contains(string(served.summaryJSON), "\\u0026"))
}

// Fetches the real SSCASN list once; run with CPNS_LIVE=1.
func TestCPNSLiveSource(t *testing.T) {
	if os.Getenv("CPNS_LIVE") != "1" {
		t.Skip("CPNS_LIVE not set")
	}
	db := newNoopDB(t)
	service := &CPNSFormasiService{DB: db}
	start := time.Now()
	status, err := service.Refresh(context.Background())
	require.NoError(t, err)
	t.Logf("live: %d formasi, %d kebutuhan, %d KB gzip, version %s, in %s", status.TotalFormasi, status.TotalKebutuhan, status.DataGzipBytes/1024, status.Version, time.Since(start))
	assert.Greater(t, status.TotalFormasi, 1000)
}

// newNoopDB is a database the live test may write its cache to; it points at
// TEST_DATABASE_URL when set, and otherwise saving just fails (and is logged).
func newNoopDB(t *testing.T) *gorm.DB {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "host=127.0.0.1 port=1 user=none dbname=none sslmode=disable connect_timeout=1"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skip("no database: " + err.Error())
	}
	return db
}
