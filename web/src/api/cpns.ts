import { useEffect, useSyncExternalStore } from 'react';
import axios from 'axios';

/*
 * The formation data comes from the cpns-sync service (its own server and
 * domain), not from the TELISIK backend. A plain client without extra
 * headers keeps every request a "simple" CORS request (no preflight).
 */
const httpRequest = axios.create({
  baseURL: import.meta.env.VITE_CPNS_API_URL || import.meta.env.VITE_BASE_URL,
  timeout: 60000
});
import { idbDelete, idbGet, idbSet } from '../helpers/idbCache';

/*
 * CPNS 2026 formations (from SSCASN BKN, prepared by our backend).
 *
 * The full list (~250 KB compressed) is kept in IndexedDB so returning
 * visitors see it at once. It never gets stuck: every visit first shows the
 * saved copy, then asks the server for the current version (a tiny request)
 * and downloads the list again only when the version differs. Long-open tabs
 * check again when they come back into view, and a detail request for an
 * outdated copy (409) triggers an update too.
 */

/** Bump when the stored shape changes: older copies are then ignored. */
const SCHEMA = 1;
const CACHE_KEY = 'cpns-2026';
const RECHECK_MS = 10 * 60 * 1000;

export type CPNSRow = [
  instansi: number,
  jabatan: number,
  jenis: number,
  pendidikan: number[],
  jurusan: number[],
  kebutuhan: number,
  gajiMin: number,
  gajiMax: number,
  usiaMax: number,
  flags: number,
  provinsi: number,
  wilayah: number,
  unit: number
];

export const COL = {
  instansi: 0,
  jabatan: 1,
  jenis: 2,
  pendidikan: 3,
  jurusan: 4,
  kebutuhan: 5,
  gajiMin: 6,
  gajiMax: 7,
  usiaMax: 8,
  flags: 9,
  provinsi: 10,
  wilayah: 11,
  unit: 12
} as const;

export const FLAG_DISABILITAS = 1;
export const FLAG_STR = 2;

export interface CPNSData {
  version: string;
  event: string;
  dict: {
    instansi: string[];
    jabatan: string[];
    jenis: string[];
    pendidikan: string[];
    jurusan: string[];
    provinsi: string[];
    wilayah: string[];
    unit: string[];
    persyaratan: string[];
  };
  rows: CPNSRow[];
}

export interface CPNSCount {
  label: string;
  jumlah: number;
  formasi: number;
}

export interface CPNSSummary {
  version: string;
  event: string;
  fetched_at: string;
  total_kebutuhan: number;
  total_formasi: number;
  total_instansi: number;
  total_jabatan: number;
  total_jurusan: number;
  gaji_min: number;
  gaji_max: number;
  formasi_khusus: number;
  instansi: CPNSCount[];
  jenis: CPNSCount[];
  pendidikan: CPNSCount[];
  wilayah: CPNSCount[];
  jabatan_teratas: CPNSCount[];
  jurusan_teratas: CPNSCount[];
}

export interface CPNSDetail {
  bkn_id: string;
  jabatan_kode: string;
  lokasi: string;
  jobdesc: string;
  usia_min: number;
  persyaratan: { nama: string; wajib: boolean }[];
}

interface CacheRecord {
  schema: number;
  version: string;
  fetchedAt: string;
  checkedAt: number;
  data: CPNSData;
}

interface Meta {
  version: string;
  fetched_at: string;
}

export type SyncStatus =
  'loading' | 'checking' | 'updating' | 'ready' | 'offline' | 'error';

export interface CPNSState {
  data?: CPNSData;
  fetchedAt?: string;
  status: SyncStatus;
  /** Where the data on screen came from. */
  from?: 'cache' | 'network';
}

// ---------- shared store (one sync for every component) ----------

let state: CPNSState = { status: 'loading' };
let lastCheck = 0;
let syncing: Promise<void> | undefined;
let started = false;
const listeners = new Set<() => void>();

function set(next: Partial<CPNSState>) {
  state = { ...state, ...next };
  listeners.forEach((notify) => notify());
}

const getMeta = async () =>
  (await httpRequest.get('/public/cpns-2026/meta')).data.payload as Meta;
const getData = async () =>
  (await httpRequest.get('/public/cpns-2026/data')).data as CPNSData;

function validData(data: unknown): data is CPNSData {
  const d = data as CPNSData;
  return (
    !!d &&
    typeof d.version === 'string' &&
    Array.isArray(d.rows) &&
    !!d.dict &&
    Array.isArray(d.dict.jurusan)
  );
}

/** Compares the shown copy with the server and downloads a newer one. */
function sync(): Promise<void> {
  if (syncing) return syncing;
  syncing = (async () => {
    const hadData = !!state.data;
    if (hadData) set({ status: 'checking' });
    try {
      const meta = await getMeta();
      lastCheck = Date.now();
      if (state.data && state.data.version === meta.version) {
        set({ status: 'ready', fetchedAt: meta.fetched_at });
        const saved = await idbGet<CacheRecord>(CACHE_KEY);
        if (saved && saved.version === meta.version) {
          idbSet(CACHE_KEY, {
            ...saved,
            fetchedAt: meta.fetched_at,
            checkedAt: lastCheck
          });
        }
        return;
      }
      set({ status: hadData ? 'updating' : 'loading' });
      const data = await getData();
      if (!validData(data)) throw new Error('data formasi tidak valid');
      set({
        data,
        fetchedAt: meta.fetched_at,
        status: 'ready',
        from: 'network'
      });
      const record: CacheRecord = {
        schema: SCHEMA,
        version: data.version,
        fetchedAt: meta.fetched_at,
        checkedAt: lastCheck,
        data
      };
      if (!(await idbSet(CACHE_KEY, record))) {
        // Storage full or blocked: keep working from memory.
      }
    } catch {
      set({ status: state.data ? 'offline' : 'error' });
    }
  })().finally(() => {
    syncing = undefined;
  });
  return syncing;
}

async function start() {
  if (started) return;
  started = true;
  const saved = await idbGet<CacheRecord>(CACHE_KEY);
  if (saved && saved.schema === SCHEMA && validData(saved.data)) {
    set({
      data: saved.data,
      fetchedAt: saved.fetchedAt,
      status: 'checking',
      from: 'cache'
    });
  } else if (saved) {
    idbDelete(CACHE_KEY); // an older format: drop it
  }
  await sync();
  document.addEventListener('visibilitychange', () => {
    if (
      document.visibilityState === 'visible' &&
      Date.now() - lastCheck > RECHECK_MS
    )
      sync();
  });
}

/** Checks the server again now (e.g. after a 409 from a detail request). */
export const resyncCPNS = () => sync();

/** The CPNS 2026 list with its sync status; shared by every caller. */
export function useCPNSData(): CPNSState & { retry: () => void } {
  const snapshot = useSyncExternalStore(
    (notify) => {
      listeners.add(notify);
      return () => listeners.delete(notify);
    },
    () => state
  );
  useEffect(() => {
    start();
  }, []);
  return { ...snapshot, retry: () => sync() };
}

export class StaleDataError extends Error {}

/** One formation, opened. Throws StaleDataError if the copy is outdated. */
export async function getCPNSDetail(
  index: number,
  version: string
): Promise<CPNSDetail> {
  try {
    return (
      await httpRequest.get(`/public/cpns-2026/formasi/${index}`, {
        params: { v: version }
      })
    ).data.payload as CPNSDetail;
  } catch (err: any) {
    if (err?.response?.status === 409) {
      resyncCPNS();
      throw new StaleDataError('Data formasi baru saja diperbarui.');
    }
    throw err;
  }
}

/** The small overview for the landing page. */
export const getCPNSSummary = async () =>
  (await httpRequest.get('/public/cpns-2026/summary')).data
    .payload as CPNSSummary;
