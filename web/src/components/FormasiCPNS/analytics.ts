import {
  COL,
  FLAG_DISABILITAS,
  FLAG_STR,
  type CPNSData,
  type CPNSRow
} from '../../api/cpns';

export interface Filters {
  q: string;
  jurusan: number[];
  pendidikan: number[];
  instansi: number[];
  wilayah: number[];
  provinsi: number[];
  jenis: number[];
  /** The applicant's age: keeps formations whose maximum age allows it. */
  usia?: number;
  /** Minimum of the highest monthly income. */
  gaji?: number;
  disabilitas: boolean;
  tanpaStr: boolean;
}

export const EMPTY_FILTERS: Filters = {
  q: '',
  jurusan: [],
  pendidikan: [],
  instansi: [],
  wilayah: [],
  provinsi: [],
  jenis: [],
  disabilitas: false,
  tanpaStr: false
};

export const activeFilterCount = (f: Filters) =>
  (f.q.trim() ? 1 : 0) +
  [f.jurusan, f.pendidikan, f.instansi, f.wilayah, f.provinsi, f.jenis].filter(
    (list) => list.length
  ).length +
  (f.usia ? 1 : 0) +
  (f.gaji ? 1 : 0) +
  (f.disabilitas ? 1 : 0) +
  (f.tanpaStr ? 1 : 0);

// ---------- text search ----------

const lowered = new WeakMap<
  CPNSData,
  Record<'jabatan' | 'instansi' | 'unit' | 'jurusan' | 'provinsi', string[]>
>();

function lowerDict(data: CPNSData) {
  let cached = lowered.get(data);
  if (!cached) {
    const low = (list: string[]) => list.map((s) => s.toLowerCase());
    cached = {
      jabatan: low(data.dict.jabatan),
      instansi: low(data.dict.instansi),
      unit: low(data.dict.unit),
      jurusan: low(data.dict.jurusan),
      provinsi: low(data.dict.provinsi)
    };
    lowered.set(data, cached);
  }
  return cached;
}

/** For each word: which jabatan/instansi/unit/jurusan/provinsi contain it. */
function textMatcher(data: CPNSData, q: string) {
  const words = q.toLowerCase().split(/\s+/).filter(Boolean);
  if (!words.length) return undefined;
  const dict = lowerDict(data);
  const hits = words.map((word) => {
    const mark = (list: string[]) => {
      const out = new Uint8Array(list.length);
      list.forEach((text, i) => {
        if (text.includes(word)) out[i] = 1;
      });
      return out;
    };
    return {
      jabatan: mark(dict.jabatan),
      instansi: mark(dict.instansi),
      unit: mark(dict.unit),
      jurusan: mark(dict.jurusan),
      provinsi: mark(dict.provinsi)
    };
  });
  return (row: CPNSRow) =>
    hits.every(
      (h) =>
        h.jabatan[row[COL.jabatan]] ||
        h.instansi[row[COL.instansi]] ||
        h.unit[row[COL.unit]] ||
        (row[COL.provinsi] >= 0 && h.provinsi[row[COL.provinsi]]) ||
        row[COL.jurusan].some((m) => h.jurusan[m])
    );
}

// ---------- filtering ----------

/** Row positions that pass every filter. */
export function filterRows(data: CPNSData, f: Filters): number[] {
  const text = textMatcher(data, f.q.trim());
  const set = (list: number[]) => (list.length ? new Set(list) : undefined);
  const jurusan = set(f.jurusan);
  const pendidikan = set(f.pendidikan);
  const instansi = set(f.instansi);
  const wilayah = set(f.wilayah);
  const provinsi = set(f.provinsi);
  const jenis = set(f.jenis);
  const out: number[] = [];
  data.rows.forEach((row, index) => {
    if (instansi && !instansi.has(row[COL.instansi])) return;
    if (jenis && !jenis.has(row[COL.jenis])) return;
    if (wilayah && !wilayah.has(row[COL.wilayah])) return;
    if (provinsi && !provinsi.has(row[COL.provinsi])) return;
    if (pendidikan && !row[COL.pendidikan].some((p) => pendidikan.has(p)))
      return;
    if (jurusan && !row[COL.jurusan].some((m) => jurusan.has(m))) return;
    if (f.usia && row[COL.usiaMax] > 0 && f.usia > row[COL.usiaMax]) return;
    if (f.gaji && row[COL.gajiMax] < f.gaji) return;
    if (f.disabilitas && !(row[COL.flags] & FLAG_DISABILITAS)) return;
    if (f.tanpaStr && row[COL.flags] & FLAG_STR) return;
    if (text && !text(row)) return;
    out.push(index);
  });
  return out;
}

// ---------- aggregation ----------

export interface Bucket {
  label: string;
  key: number;
  kebutuhan: number;
  formasi: number;
}

export const GAJI_BANDS = [
  { label: '< 5 jt', max: 5_000_000 },
  { label: '5–7 jt', max: 7_000_000 },
  { label: '7–9 jt', max: 9_000_000 },
  { label: '9–11 jt', max: 11_000_000 },
  { label: '11–13 jt', max: 13_000_000 },
  { label: '13–15 jt', max: 15_000_000 },
  { label: '≥ 15 jt', max: Infinity }
];

export const KURSI_BANDS = [
  { label: '1', max: 1 },
  { label: '2', max: 2 },
  { label: '3', max: 3 },
  { label: '4–5', max: 5 },
  { label: '6–10', max: 10 },
  { label: '> 10', max: Infinity }
];

export interface Analytics {
  kebutuhan: number;
  formasi: number;
  instansiCount: number;
  jabatanCount: number;
  jurusanCount: number;
  gajiRata: number;
  gajiTertinggi: number;
  gajiTerendah: number;
  satuKursi: number;
  khusus: number;
  disabilitas: number;
  butuhStr: number;
  instansi: Bucket[];
  jenis: Bucket[];
  pendidikan: Bucket[];
  wilayah: Bucket[];
  provinsi: Bucket[];
  jabatan: Bucket[];
  jurusan: Bucket[];
  gaji: Bucket[];
  kursi: Bucket[];
  usia: Bucket[];
}

function toBuckets(
  map: Map<number, [number, number]>,
  label: (key: number) => string,
  sortByKey = false
): Bucket[] {
  const list = [...map.entries()].map(([key, [kebutuhan, formasi]]) => ({
    key,
    label: label(key),
    kebutuhan,
    formasi
  }));
  return list.sort((a, b) =>
    sortByKey
      ? a.key - b.key
      : b.kebutuhan - a.kebutuhan || a.label.localeCompare(b.label)
  );
}

export function analyse(data: CPNSData, indices: number[]): Analytics {
  const maps = {
    instansi: new Map<number, [number, number]>(),
    jenis: new Map<number, [number, number]>(),
    pendidikan: new Map<number, [number, number]>(),
    wilayah: new Map<number, [number, number]>(),
    provinsi: new Map<number, [number, number]>(),
    jabatan: new Map<number, [number, number]>(),
    jurusan: new Map<number, [number, number]>(),
    gaji: new Map<number, [number, number]>(),
    kursi: new Map<number, [number, number]>(),
    usia: new Map<number, [number, number]>()
  };
  const add = (map: Map<number, [number, number]>, key: number, n: number) => {
    const cur = map.get(key);
    if (cur) {
      cur[0] += n;
      cur[1] += 1;
    } else map.set(key, [n, 1]);
  };
  const umum = data.dict.jenis.findIndex((j) => j.toUpperCase() === 'UMUM');
  let kebutuhan = 0,
    gajiSum = 0,
    gajiWeight = 0,
    gajiTertinggi = 0,
    gajiTerendah = 0,
    satuKursi = 0,
    khusus = 0,
    disabilitas = 0,
    butuhStr = 0;

  for (const index of indices) {
    const row = data.rows[index];
    const n = row[COL.kebutuhan];
    kebutuhan += n;
    add(maps.instansi, row[COL.instansi], n);
    add(maps.jenis, row[COL.jenis], n);
    add(maps.wilayah, row[COL.wilayah], n);
    if (row[COL.provinsi] >= 0) add(maps.provinsi, row[COL.provinsi], n);
    add(maps.jabatan, row[COL.jabatan], n);
    row[COL.pendidikan].forEach((p) => add(maps.pendidikan, p, n));
    row[COL.jurusan].forEach((m) => add(maps.jurusan, m, n));
    const gMin = row[COL.gajiMin];
    const gMax = row[COL.gajiMax];
    if (gMax > 0) {
      const mid = gMin > 0 ? (gMin + gMax) / 2 : gMax;
      gajiSum += mid * n;
      gajiWeight += n;
      gajiTertinggi = Math.max(gajiTertinggi, gMax);
      add(
        maps.gaji,
        GAJI_BANDS.findIndex((band) => gMax < band.max),
        n
      );
    }
    if (gMin > 0 && (!gajiTerendah || gMin < gajiTerendah)) gajiTerendah = gMin;
    add(
      maps.kursi,
      KURSI_BANDS.findIndex((band) => n <= band.max),
      n
    );
    if (row[COL.usiaMax] > 0) add(maps.usia, row[COL.usiaMax], n);
    if (n === 1) satuKursi += 1;
    if (row[COL.jenis] !== umum) khusus += n;
    if (row[COL.flags] & FLAG_DISABILITAS) disabilitas += n;
    if (row[COL.flags] & FLAG_STR) butuhStr += n;
  }
  const d = data.dict;
  return {
    kebutuhan,
    formasi: indices.length,
    instansiCount: maps.instansi.size,
    jabatanCount: maps.jabatan.size,
    jurusanCount: maps.jurusan.size,
    gajiRata: gajiWeight ? gajiSum / gajiWeight : 0,
    gajiTertinggi,
    gajiTerendah,
    satuKursi,
    khusus,
    disabilitas,
    butuhStr,
    instansi: toBuckets(maps.instansi, (k) => d.instansi[k]),
    jenis: toBuckets(maps.jenis, (k) => d.jenis[k]),
    pendidikan: toBuckets(maps.pendidikan, (k) => d.pendidikan[k]),
    wilayah: toBuckets(maps.wilayah, (k) => d.wilayah[k]),
    provinsi: toBuckets(maps.provinsi, (k) => d.provinsi[k]),
    jabatan: toBuckets(maps.jabatan, (k) => d.jabatan[k]),
    jurusan: toBuckets(maps.jurusan, (k) => d.jurusan[k]),
    gaji: toBuckets(maps.gaji, (k) => GAJI_BANDS[k].label, true),
    kursi: toBuckets(maps.kursi, (k) => KURSI_BANDS[k].label, true),
    usia: toBuckets(maps.usia, (k) => `${k} tahun`, true)
  };
}

/** Total demand per jurusan over the whole list, for the jurusan picker. */
const jurusanTotals = new WeakMap<CPNSData, number[]>();
export function jurusanDemand(data: CPNSData): number[] {
  let totals = jurusanTotals.get(data);
  if (!totals) {
    totals = new Array(data.dict.jurusan.length).fill(0);
    for (const row of data.rows)
      for (const m of row[COL.jurusan]) totals[m] += row[COL.kebutuhan];
    jurusanTotals.set(data, totals);
  }
  return totals;
}

// ---------- formatting ----------

export const fmtNumber = (n: number) =>
  new Intl.NumberFormat('id-ID').format(Math.round(n));

export const fmtRupiah = (n: number) =>
  n >= 1_000_000
    ? `Rp${(n / 1_000_000).toLocaleString('id-ID', { maximumFractionDigits: 1 })} jt`
    : `Rp${fmtNumber(n)}`;

export const fmtRupiahFull = (n: number) => `Rp${fmtNumber(n)}`;

/** "PENELAAH TEKNIS KEBIJAKAN" -> "Penelaah Teknis Kebijakan" (keeps short acronyms). */
export function titleCase(text: string) {
  if (text !== text.toUpperCase()) return text;
  return text
    .toLowerCase()
    .split(' ')
    .map((word) =>
      /^(s-\d|d-\w+|ii|iii|iv|sd|smp|sma|smk|slta|dki|di|ri|uin|iain|rs|rsud|upt|kppg|polri)$/i.test(
        word
      )
        ? word.toUpperCase()
        : word.charAt(0).toUpperCase() + word.slice(1)
    )
    .join(' ');
}
