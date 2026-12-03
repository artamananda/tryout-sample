package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"sync"

	_ "embed"
)

// ---------- Source (SSCASN BKN) ----------

type bknRequirement struct {
	Nama      string          `json:"nama"`
	Mandatory json.RawMessage `json:"mandatory"`
}

type bknFormasi struct {
	ID              string           `json:"id"`
	NamaEvent       string           `json:"nama_event"`
	Instansi        string           `json:"instansi"`
	JenisFormasi    string           `json:"jenis_formasi"`
	JabatanKode     string           `json:"jabatan_kode"`
	NamaJabatan     string           `json:"nama_jabatan"`
	GroupPendidikan *string          `json:"group_pendidikan"`
	NamaPendidikan  *string          `json:"nama_pendidikan"`
	LokasiFormasi   string           `json:"lokasi_formasi"`
	IsDisabilitas   json.RawMessage  `json:"is_disabilitas"`
	Jumlah          int              `json:"jumlah"`
	UsiaMin         *int             `json:"usia_min"`
	UsiaMax         *int             `json:"usia_max"`
	Jobdesc         *string          `json:"jobdesc"`
	PenghasilanMin  *int64           `json:"penghasilan_min"`
	PenghasilanMax  *int64           `json:"penghasilan_max"`
	IsButuhSTR      json.RawMessage  `json:"is_butuh_str"`
	Persyaratan     []bknRequirement `json:"persyaratan"`
}

// truthy reads "1", 1, true as true; null, "0", 0, false as false.
func truthy(raw json.RawMessage) bool {
	switch strings.Trim(strings.TrimSpace(string(raw)), `"`) {
	case "1", "true":
		return true
	}
	return false
}

func clean(text string) string { return strings.Join(strings.Fields(text), " ") }

func splitPipe(text *string) []string {
	if text == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(*text, "|") {
		part = clean(part)
		if part != "" && !seen[part] {
			seen[part] = true
			out = append(out, part)
		}
	}
	return out
}

// decodeBKN streams the {"data": [...]} response one formation at a time, so
// the 50+ MB body is never held as one value.
func decodeBKN(body io.Reader, each func(bknFormasi) error) error {
	dec := json.NewDecoder(body)
	if _, err := dec.Token(); err != nil { // {
		return fmt.Errorf("respons BKN bukan JSON: %w", err)
	}
	found := false
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		if key != "data" {
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				return err
			}
			continue
		}
		found = true
		if _, err := dec.Token(); err != nil { // [
			return err
		}
		for dec.More() {
			var row bknFormasi
			if err := dec.Decode(&row); err != nil {
				return fmt.Errorf("baris formasi tidak terbaca: %w", err)
			}
			if err := each(row); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil { // ]
			return err
		}
	}
	if !found {
		return errors.New("respons BKN tidak berisi data formasi")
	}
	return nil
}

// ---------- Where a formation is ----------

// regionsJSON lists Indonesian provinces (with their island group) and their
// regencies/cities.
//
//go:embed regions.json
var regionsJSON []byte

type regionFile struct {
	Wilayah  []string `json:"wilayah"`
	Provinsi []struct {
		Key       string   `json:"key"`
		Name      string   `json:"name"`
		Wilayah   string   `json:"wilayah"`
		Regencies []string `json:"regencies"`
	} `json:"provinsi"`
}

type locator struct {
	wilayah      []string // island groups, then "Pusat / lintas wilayah"
	provinsi     []string // display names
	provWilayah  []int    // province -> island group
	fullNames    []string // "KABUPATEN X" / "KOTA X", longest first
	fullProv     map[string]int
	provNames    []string // province keys and aliases, longest first
	provByName   map[string]int
	bareNames    []string // regency names without prefix, unique to one province
	bareProv     map[string]int
	islandPhrase *regexp.Regexp
	islandWords  []struct {
		word    string
		wilayah int
	}
}

var (
	locatorOnce sync.Once
	sharedLoc   *locator
)

func getLocator() *locator {
	locatorOnce.Do(func() {
		var file regionFile
		if err := json.Unmarshal(regionsJSON, &file); err != nil {
			panic("regions.json: " + err.Error())
		}
		loc := &locator{fullProv: map[string]int{}, provByName: map[string]int{}, bareProv: map[string]int{}}
		loc.wilayah = append(append([]string{}, file.Wilayah...), "Pusat / lintas wilayah")
		wilIndex := map[string]int{}
		for i, w := range file.Wilayah {
			wilIndex[w] = i
		}
		bareCount := map[string]map[int]bool{}
		aliases := map[string][]string{"DKI JAKARTA": {"JAKARTA"}, "DI YOGYAKARTA": {"YOGYAKARTA", "JOGJAKARTA"}, "KEPULAUAN BANGKA BELITUNG": {"BANGKA BELITUNG"}}
		for i, p := range file.Provinsi {
			loc.provinsi = append(loc.provinsi, p.Name)
			loc.provWilayah = append(loc.provWilayah, wilIndex[p.Wilayah])
			for _, name := range append([]string{p.Key}, aliases[p.Key]...) {
				loc.provByName[name] = i
				loc.provNames = append(loc.provNames, name)
			}
			for _, r := range p.Regencies {
				loc.fullProv[r] = i
				loc.fullNames = append(loc.fullNames, r)
				bare := strings.TrimPrefix(strings.TrimPrefix(r, "KABUPATEN "), "KOTA ")
				if bareCount[bare] == nil {
					bareCount[bare] = map[int]bool{}
				}
				bareCount[bare][i] = true
			}
		}
		for bare, provs := range bareCount {
			if len(provs) == 1 && len(bare) >= 5 {
				for p := range provs {
					loc.bareProv[bare] = p
				}
				loc.bareNames = append(loc.bareNames, bare)
			}
		}
		byLen := func(list []string) {
			sort.Slice(list, func(a, b int) bool {
				if len(list[a]) != len(list[b]) {
					return len(list[a]) > len(list[b])
				}
				return list[a] < list[b]
			})
		}
		byLen(loc.fullNames)
		byLen(loc.provNames)
		byLen(loc.bareNames)
		// Regional offices ("Balai ... Wilayah Maluku dan Papua") cover several provinces.
		loc.islandPhrase = regexp.MustCompile(` WILAYAH (SUMATERA|SUMATRA|KALIMANTAN|SULAWESI|MALUKU|PAPUA|JAWA|BALI|NUSA TENGGARA) `)
		for _, w := range []struct{ word, group string }{
			{"SUMATERA", "Sumatera"}, {"SUMATRA", "Sumatera"}, {"KALIMANTAN", "Kalimantan"}, {"SULAWESI", "Sulawesi"},
			{"MALUKU", "Maluku & Papua"}, {"PAPUA", "Maluku & Papua"},
			{"JAWA", "Jawa, Bali & Nusa Tenggara"}, {"BALI", "Jawa, Bali & Nusa Tenggara"}, {"NUSA TENGGARA", "Jawa, Bali & Nusa Tenggara"},
		} {
			if idx, ok := wilIndex[w.group]; ok {
				loc.islandWords = append(loc.islandWords, struct {
					word    string
					wilayah int
				}{w.word, idx})
			}
		}
		sharedLoc = loc
	})
	return sharedLoc
}

var (
	kabDot   = regexp.MustCompile(`\bKAB\.?\s+|\bKAB\.`)
	nonAlnum = regexp.MustCompile(`[^A-Z0-9]+`)
)

func normPlace(text string) string {
	text = strings.ToUpper(text)
	text = kabDot.ReplaceAllString(text, " KABUPATEN ")
	return " " + strings.TrimSpace(nonAlnum.ReplaceAllString(text, " ")) + " "
}

// place returns the province (-1 when unknown) and island group of a
// formation's location. The first segment is the agency itself and is skipped.
func (loc *locator) place(lokasi string) (int, int) {
	segments := strings.Split(lokasi, "|")
	tail := lokasi
	if len(segments) > 1 {
		tail = strings.Join(segments[1:], " ")
	}
	text := normPlace(tail)
	contains := func(name string) bool { return strings.Contains(text, " "+name+" ") }

	for _, name := range loc.fullNames {
		if contains(name) {
			p := loc.fullProv[name]
			return p, loc.provWilayah[p]
		}
	}
	if m := loc.islandPhrase.FindStringSubmatch(text); m != nil {
		for _, w := range loc.islandWords {
			if w.word == m[1] {
				return -1, w.wilayah
			}
		}
	}
	for _, name := range loc.provNames {
		if contains(name) {
			p := loc.provByName[name]
			return p, loc.provWilayah[p]
		}
	}
	for _, name := range loc.bareNames {
		if contains(name) {
			p := loc.bareProv[name]
			return p, loc.provWilayah[p]
		}
	}
	for _, w := range loc.islandWords {
		if contains(w.word) {
			return -1, w.wilayah
		}
	}
	return -1, len(loc.wilayah) - 1
}

// ---------- Processed snapshot ----------

// CPNSDict holds the distinct values that rows refer to by index.
type CPNSDict struct {
	Instansi    []string `json:"instansi"`
	Jabatan     []string `json:"jabatan"`
	Jenis       []string `json:"jenis"`
	Pendidikan  []string `json:"pendidikan"`
	Jurusan     []string `json:"jurusan"`
	Provinsi    []string `json:"provinsi"`
	Wilayah     []string `json:"wilayah"`
	Unit        []string `json:"unit"`
	Persyaratan []string `json:"persyaratan"`
}

// CPNSData is what the web downloads once and keeps in IndexedDB. Each row is
// [instansi, jabatan, jenis, [pendidikan], [jurusan], kebutuhan, gaji_min,
// gaji_max, usia_max, flags, provinsi(-1), wilayah, unit]; flags: 1 = open to
// applicants with a disability, 2 = needs an STR. A row's position is its id.
type CPNSData struct {
	Version string          `json:"version"`
	Event   string          `json:"event"`
	Dict    CPNSDict        `json:"dict"`
	Rows    [][]interface{} `json:"rows"`
}

const (
	cpnsColInstansi = iota
	cpnsColJabatan
	cpnsColJenis
	cpnsColPendidikan
	cpnsColJurusan
	cpnsColJumlah
	cpnsColGajiMin
	cpnsColGajiMax
	cpnsColUsiaMax
	cpnsColFlags
	cpnsColProvinsi
	cpnsColWilayah
	cpnsColUnit
)

// CPNSDetail is the part of a formation shown only when it is opened.
type CPNSDetail struct {
	BKNID       string `json:"bkn_id"`
	JabatanKode string `json:"jabatan_kode"`
	Lokasi      string `json:"lokasi"`
	Jobdesc     string `json:"jobdesc"`
	UsiaMin     int    `json:"usia_min"`
	// Persyaratan holds indices into Dict.Persyaratan; negative = optional (-(i+1)).
	Persyaratan []int `json:"persyaratan"`
}

// CPNSCount is one bar of a summary chart.
type CPNSCount struct {
	Label   string `json:"label"`
	Jumlah  int    `json:"jumlah"`
	Formasi int    `json:"formasi"`
}

// CPNSSummary is the small overview for the landing page.
type CPNSSummary struct {
	Version        string      `json:"version"`
	Event          string      `json:"event"`
	FetchedAt      string      `json:"fetched_at"`
	TotalKebutuhan int         `json:"total_kebutuhan"`
	TotalFormasi   int         `json:"total_formasi"`
	TotalInstansi  int         `json:"total_instansi"`
	TotalJabatan   int         `json:"total_jabatan"`
	TotalJurusan   int         `json:"total_jurusan"`
	GajiMin        int64       `json:"gaji_min"`
	GajiMax        int64       `json:"gaji_max"`
	FormasiKhusus  int         `json:"formasi_khusus"`
	Instansi       []CPNSCount `json:"instansi"`
	Jenis          []CPNSCount `json:"jenis"`
	Pendidikan     []CPNSCount `json:"pendidikan"`
	Wilayah        []CPNSCount `json:"wilayah"`
	JabatanTeratas []CPNSCount `json:"jabatan_teratas"`
	JurusanTeratas []CPNSCount `json:"jurusan_teratas"`
}

type cpnsSnapshot struct {
	Data    CPNSData     `json:"data"`
	Details []CPNSDetail `json:"details"`
}

type dictBuilder struct {
	index  map[string]int
	values []string
}

func newDict() *dictBuilder { return &dictBuilder{index: map[string]int{}} }

func (d *dictBuilder) id(value string) int {
	if i, ok := d.index[value]; ok {
		return i
	}
	d.index[value] = len(d.values)
	d.values = append(d.values, value)
	return len(d.values) - 1
}

// buildSnapshot turns the BKN response into the compact data and details.
func buildSnapshot(body io.Reader) (*cpnsSnapshot, error) {
	loc := getLocator()
	instansi, jabatan, jenis, pendidikan, jurusan, unit, syarat := newDict(), newDict(), newDict(), newDict(), newDict(), newDict(), newDict()
	snap := &cpnsSnapshot{}
	event := ""
	err := decodeBKN(body, func(row bknFormasi) error {
		if event == "" {
			event = clean(row.NamaEvent)
		}
		var groups, majors []int
		for _, g := range splitPipe(row.GroupPendidikan) {
			groups = append(groups, pendidikan.id(g))
		}
		for _, m := range splitPipe(row.NamaPendidikan) {
			majors = append(majors, jurusan.id(strings.ToUpper(m)))
		}
		if groups == nil {
			groups = []int{}
		}
		if majors == nil {
			majors = []int{}
		}
		flags := 0
		if truthy(row.IsDisabilitas) {
			flags |= 1
		}
		if truthy(row.IsButuhSTR) {
			flags |= 2
		}
		var gajiMin, gajiMax int64
		if row.PenghasilanMin != nil {
			gajiMin = *row.PenghasilanMin
		}
		if row.PenghasilanMax != nil {
			gajiMax = *row.PenghasilanMax
		}
		usiaMax, usiaMin := 0, 0
		if row.UsiaMax != nil {
			usiaMax = *row.UsiaMax
		}
		if row.UsiaMin != nil {
			usiaMin = *row.UsiaMin
		}
		lokasi := clean(strings.ReplaceAll(row.LokasiFormasi, "\t", " "))
		segments := strings.Split(lokasi, "|")
		unitName := clean(segments[len(segments)-1])
		prov, wil := loc.place(lokasi)
		jenisName := clean(row.JenisFormasi)
		if jenisName == "" {
			jenisName = "UMUM"
		}

		snap.Data.Rows = append(snap.Data.Rows, []interface{}{
			instansi.id(clean(row.Instansi)), jabatan.id(clean(row.NamaJabatan)), jenis.id(jenisName),
			groups, majors, row.Jumlah, gajiMin, gajiMax, usiaMax, flags, prov, wil, unit.id(unitName),
		})
		var reqs []int
		for _, r := range row.Persyaratan {
			id := syarat.id(clean(r.Nama))
			if !truthy(r.Mandatory) {
				id = -(id + 1)
			}
			reqs = append(reqs, id)
		}
		jobdesc := ""
		if row.Jobdesc != nil {
			jobdesc = strings.TrimSpace(*row.Jobdesc)
		}
		snap.Details = append(snap.Details, CPNSDetail{
			BKNID: row.ID, JabatanKode: row.JabatanKode, Lokasi: strings.ReplaceAll(lokasi, " | ", " › "),
			Jobdesc: jobdesc, UsiaMin: usiaMin, Persyaratan: reqs,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(snap.Data.Rows) == 0 {
		return nil, errors.New("data formasi dari BKN kosong")
	}
	snap.Data.Event = event
	snap.Data.Dict = CPNSDict{
		Instansi: instansi.values, Jabatan: jabatan.values, Jenis: jenis.values, Pendidikan: pendidikan.values,
		Jurusan: jurusan.values, Provinsi: loc.provinsi, Wilayah: loc.wilayah, Unit: unit.values, Persyaratan: syarat.values,
	}
	return snap, nil
}

// ---------- Summary for the landing page ----------

func asInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func asInt64(v interface{}) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	}
	return 0
}

func asInts(v interface{}) []int {
	switch list := v.(type) {
	case []int:
		return list
	case []interface{}:
		out := make([]int, 0, len(list))
		for _, item := range list {
			out = append(out, asInt(item))
		}
		return out
	}
	return nil
}

func topCounts(labels []string, jumlah, formasi map[int]int, limit int) []CPNSCount {
	out := make([]CPNSCount, 0, len(jumlah))
	for i, n := range jumlah {
		out = append(out, CPNSCount{Label: labels[i], Jumlah: n, Formasi: formasi[i]})
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Jumlah != out[b].Jumlah {
			return out[a].Jumlah > out[b].Jumlah
		}
		return out[a].Label < out[b].Label
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func summarize(data *CPNSData) CPNSSummary {
	type tally struct{ jumlah, formasi map[int]int }
	newTally := func() tally { return tally{map[int]int{}, map[int]int{}} }
	ins, jen, pen, wil, jab, jur := newTally(), newTally(), newTally(), newTally(), newTally(), newTally()
	add := func(t tally, key, n int) { t.jumlah[key] += n; t.formasi[key]++ }
	s := CPNSSummary{Version: data.Version, Event: data.Event, TotalFormasi: len(data.Rows)}
	umum := -1
	for i, name := range data.Dict.Jenis {
		if strings.EqualFold(name, "UMUM") {
			umum = i
		}
	}
	for _, row := range data.Rows {
		n := asInt(row[cpnsColJumlah])
		s.TotalKebutuhan += n
		add(ins, asInt(row[cpnsColInstansi]), n)
		add(jen, asInt(row[cpnsColJenis]), n)
		add(wil, asInt(row[cpnsColWilayah]), n)
		add(jab, asInt(row[cpnsColJabatan]), n)
		for _, p := range asInts(row[cpnsColPendidikan]) {
			add(pen, p, n)
		}
		for _, m := range asInts(row[cpnsColJurusan]) {
			add(jur, m, n)
		}
		if asInt(row[cpnsColJenis]) != umum {
			s.FormasiKhusus += n
		}
		if g := asInt64(row[cpnsColGajiMin]); g > 0 && (s.GajiMin == 0 || g < s.GajiMin) {
			s.GajiMin = g
		}
		if g := asInt64(row[cpnsColGajiMax]); g > s.GajiMax {
			s.GajiMax = g
		}
	}
	s.TotalInstansi, s.TotalJabatan, s.TotalJurusan = len(data.Dict.Instansi), len(data.Dict.Jabatan), len(data.Dict.Jurusan)
	s.Instansi = topCounts(data.Dict.Instansi, ins.jumlah, ins.formasi, 8)
	s.Jenis = topCounts(data.Dict.Jenis, jen.jumlah, jen.formasi, 0)
	s.Pendidikan = topCounts(data.Dict.Pendidikan, pen.jumlah, pen.formasi, 8)
	s.Wilayah = topCounts(data.Dict.Wilayah, wil.jumlah, wil.formasi, 0)
	s.JabatanTeratas = topCounts(data.Dict.Jabatan, jab.jumlah, jab.formasi, 5)
	s.JurusanTeratas = topCounts(data.Dict.Jurusan, jur.jumlah, jur.formasi, 8)
	return s
}

// marshalNoEscape encodes JSON without escaping <, > and & (smaller, readable).
func marshalNoEscape(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
