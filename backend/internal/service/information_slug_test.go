package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Rincian Formasi CPNS 2026":           "rincian-formasi-cpns-2026",
		"  Informasi   Umum — Seleksi!  ":     "informasi-umum-seleksi",
		"Pengumuman Kelulusan (Tahap 1/2)":    "pengumuman-kelulusan-tahap-1-2",
		"Café & Résumé":                       "cafe-resume",
		"!!!":                                 "",
		"SKD: TWK, TIU, TKP — Kisi-kisi 2026": "skd-twk-tiu-tkp-kisi-kisi-2026",
	}
	for title, want := range cases {
		assert.Equal(t, want, Slugify(title), title)
	}
	long := Slugify(strings.Repeat("formasi instansi pusat ", 10))
	assert.LessOrEqual(t, len(long), maxSlugLength)
	assert.False(t, strings.HasSuffix(long, "-"))
	assert.True(t, slugPattern.MatchString(long), long)
}
