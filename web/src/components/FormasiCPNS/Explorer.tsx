import { useDeferredValue, useEffect, useMemo, useRef, useState } from 'react';
import {
  Alert,
  Button,
  Col,
  Result,
  Row,
  Segmented,
  Skeleton,
  Grid,
  Tag,
  Tooltip
} from 'antd';
import {
  CheckCircleFilled,
  CloudDownloadOutlined,
  DisconnectOutlined,
  ExportOutlined,
  SyncOutlined
} from '@ant-design/icons';
import { useSearchParams } from 'react-router-dom';
import dayjs from 'dayjs';
import ChartCard from '../kit/ChartCard';
import { useCPNSData, type CPNSData, type SyncStatus } from '../../api/cpns';
import {
  EMPTY_FILTERS,
  activeFilterCount,
  analyse,
  filterRows,
  fmtNumber,
  fmtRupiah,
  titleCase,
  type Analytics,
  type Filters
} from './analytics';
import { COLORS, donut, hBar, vBar } from './charts';
import FilterPanel from './FilterPanel';
import ResultList from './ResultList';
import DetailDrawer from './DetailDrawer';
import './FormasiCPNS.css';

// ---------- filters <-> URL (shareable links, names instead of ids) ----------

const LIST_KEYS = [
  'jurusan',
  'pendidikan',
  'instansi',
  'wilayah',
  'provinsi',
  'jenis'
] as const;

function readFilters(params: URLSearchParams, data: CPNSData): Filters {
  const f: Filters = { ...EMPTY_FILTERS, q: params.get('q') || '' };
  for (const key of LIST_KEYS) {
    const names = params.getAll(key);
    if (!names.length) continue;
    const dict = data.dict[key];
    const index = new Map(dict.map((name, i) => [name.toLowerCase(), i]));
    f[key] = names
      .map((n) => index.get(n.toLowerCase()))
      .filter((i): i is number => i !== undefined);
  }
  const usia = Number(params.get('usia'));
  const gaji = Number(params.get('gaji'));
  if (usia > 0) f.usia = usia;
  if (gaji > 0) f.gaji = gaji;
  f.disabilitas = params.get('disabilitas') === '1';
  f.tanpaStr = params.get('tanpa_str') === '1';
  return f;
}

function writeFilters(f: Filters, data: CPNSData) {
  const params = new URLSearchParams();
  if (f.q.trim()) params.set('q', f.q);
  for (const key of LIST_KEYS)
    f[key].forEach((i) => params.append(key, data.dict[key][i]));
  if (f.usia) params.set('usia', String(f.usia));
  if (f.gaji) params.set('gaji', String(f.gaji));
  if (f.disabilitas) params.set('disabilitas', '1');
  if (f.tanpaStr) params.set('tanpa_str', '1');
  return params;
}

// ---------- pieces ----------

const SyncBadge = ({
  status,
  fetchedAt,
  onRetry
}: {
  status: SyncStatus;
  fetchedAt?: string;
  onRetry: () => void;
}) => {
  const when = fetchedAt ? dayjs(fetchedAt).format('D MMM YYYY, HH:mm') : '';
  const map: Record<
    SyncStatus,
    { icon: JSX.Element; text: string; tip: string }
  > = {
    loading: {
      icon: <CloudDownloadOutlined />,
      text: 'Mengunduh data…',
      tip: 'Pertama kali dibuka: data disimpan di perangkat agar berikutnya langsung tampil.'
    },
    checking: {
      icon: <SyncOutlined spin />,
      text: 'Memeriksa pembaruan…',
      tip: 'Menampilkan data tersimpan sambil memeriksa versi terbaru.'
    },
    updating: {
      icon: <SyncOutlined spin />,
      text: 'Mengunduh versi terbaru…',
      tip: 'Ada data baru dari BKN, sedang diperbarui.'
    },
    ready: {
      icon: <CheckCircleFilled />,
      text: `Data terbaru · ${when}`,
      tip: 'Sudah sama dengan versi terbaru di server.'
    },
    offline: {
      icon: <DisconnectOutlined />,
      text: `Data tersimpan · ${when}`,
      tip: 'Tidak bisa memeriksa pembaruan. Klik untuk coba lagi.'
    },
    error: {
      icon: <DisconnectOutlined />,
      text: 'Gagal memuat',
      tip: 'Klik untuk coba lagi.'
    }
  };
  const item = map[status];
  return (
    <Tooltip title={item.tip}>
      <Tag
        className={`fc-sync is-${status}`}
        icon={item.icon}
        onClick={
          status === 'offline' || status === 'error' ? onRetry : undefined
        }
      >
        {item.text}
      </Tag>
    </Tooltip>
  );
};

const Kpi = ({
  label,
  value,
  hint
}: {
  label: string;
  value: string;
  hint?: string;
}) => (
  <div className="fc-kpi">
    <span className="fc-kpi-label">{label}</span>
    <strong className="fc-kpi-value">{value}</strong>
    {hint && <span className="fc-kpi-hint">{hint}</span>}
  </div>
);

function insights(a: Analytics, filtered: boolean): string[] {
  if (!a.formasi) return [];
  const out: string[] = [];
  const top = a.instansi[0];
  if (top)
    out.push(
      `${top.label} membuka kebutuhan terbanyak: ${fmtNumber(top.kebutuhan)} kursi (${Math.round((top.kebutuhan / a.kebutuhan) * 100)}%).`
    );
  if (a.jabatan[0])
    out.push(
      `Jabatan paling banyak dibutuhkan: ${titleCase(a.jabatan[0].label)} (${fmtNumber(a.jabatan[0].kebutuhan)} kursi).`
    );
  if (a.jurusan[0])
    out.push(
      `Jurusan yang paling sering diterima: ${a.jurusan[0].label}, ${a.jurusan[1] ? `${a.jurusan[1].label}, ` : ''}dan ${a.jurusan[2]?.label || 'lainnya'}.`
    );
  const share = Math.round((a.satuKursi / a.formasi) * 100);
  out.push(
    `${share}% formasi hanya membuka 1 kursi${filtered ? '' : ', jadi persaingan per formasi bisa sangat ketat'}.`
  );
  if (a.gajiTertinggi)
    out.push(
      `Penghasilan berkisar ${fmtRupiah(a.gajiTerendah)} sampai ${fmtRupiah(a.gajiTertinggi)} per bulan, rata-rata ±${fmtRupiah(a.gajiRata)}.`
    );
  return out;
}

// ---------- explorer ----------

/**
 * CPNS 2026 formations on the landing page: filters, analytics and the full
 * list. Loaded on demand (it carries the charts).
 */
const FormasiCPNSExplorer = () => {
  const { data, status, fetchedAt, retry } = useCPNSData();
  const compact = !Grid.useBreakpoint().md;
  // Phones show the first charts; the rest are one tap away.
  const [allCharts, setAllCharts] = useState(false);
  const [params, setParams] = useSearchParams();
  const [filters, setFilters] = useState<Filters>(EMPTY_FILTERS);
  const [ready, setReady] = useState(false);
  const [open, setOpen] = useState<number>();
  const [wilayahView, setWilayahView] = useState<'wilayah' | 'provinsi'>(
    'wilayah'
  );

  // Filters from the link once the data (and its names) is here.
  useEffect(() => {
    if (data && !ready) {
      setFilters(readFilters(params, data));
      setReady(true);
    }
  }, [data, ready, params]);

  // A newer copy may number things differently: carry the filters over by name.
  const shown = useRef<CPNSData>();
  useEffect(() => {
    const previous = shown.current;
    shown.current = data;
    if (data && previous && previous !== data && ready) {
      setFilters((current) =>
        readFilters(writeFilters(current, previous), data)
      );
      setOpen(undefined);
    }
  }, [data, ready]);

  const change = (next: Filters) => {
    setFilters(next);
    if (data) setParams(writeFilters(next, data), { replace: true });
  };

  // Typing stays smooth: the heavy work follows a moment later.
  const deferred = useDeferredValue(filters);
  const indices = useMemo(
    () => (data ? filterRows(data, deferred) : []),
    [data, deferred]
  );
  const stats = useMemo(
    () => (data ? analyse(data, indices) : undefined),
    [data, indices]
  );
  const highlight = useMemo(() => new Set(filters.jurusan), [filters.jurusan]);
  const filtered = activeFilterCount(deferred) > 0;
  const busy = deferred !== filters;

  const header = (
    <div className="fc-toolbar">
      <span className="fc-muted">
        {data?.event || 'Seleksi CASN Nasional 2026'} · Sumber data:{' '}
        <a
          href="https://sscasn.bkn.go.id"
          target="_blank"
          rel="noopener noreferrer"
        >
          SSCASN BKN <ExportOutlined />
        </a>
      </span>
      <SyncBadge status={status} fetchedAt={fetchedAt} onRetry={retry} />
    </div>
  );

  if (!data) {
    return (
      <div className="fc-explorer">
        {header}
        {status === 'error' ? (
          <section className="fc-panel">
            <Result
              status="warning"
              title="Data formasi belum bisa dimuat"
              subTitle="Server sedang menyiapkan data dari BKN atau koneksi terputus."
              extra={
                <Button type="primary" onClick={retry}>
                  Coba lagi
                </Button>
              }
            />
          </section>
        ) : (
          <>
            <section className="fc-panel fc-pad">
              <Skeleton active paragraph={{ rows: 2 }} />
            </section>
            <Row gutter={[16, 16]}>
              {[0, 1, 2, 3].map((i) => (
                <Col key={i} xs={24} lg={12}>
                  <section className="fc-panel fc-pad">
                    <Skeleton active paragraph={{ rows: 6 }} />
                  </section>
                </Col>
              ))}
            </Row>
          </>
        )}
      </div>
    );
  }

  const a = stats!;
  const notes = insights(a, filtered);

  return (
    <div className={`fc-explorer${busy ? ' is-busy' : ''}`}>
      {header}

      <section className="fc-panel fc-pad">
        <FilterPanel data={data} filters={filters} onChange={change} />
      </section>

      <div className="fc-kpis">
        <Kpi
          label="Total kebutuhan"
          value={fmtNumber(a.kebutuhan)}
          hint={`${fmtNumber(a.formasi)} formasi`}
        />
        <Kpi
          label="Instansi"
          value={fmtNumber(a.instansiCount)}
          hint={`${fmtNumber(a.jabatanCount)} jabatan`}
        />
        <Kpi
          label="Jurusan diterima"
          value={fmtNumber(a.jurusanCount)}
          hint="nama program studi"
        />
        <Kpi
          label="Rata-rata penghasilan"
          value={a.gajiRata ? fmtRupiah(a.gajiRata) : '—'}
          hint={
            a.gajiTertinggi
              ? `tertinggi ${fmtRupiah(a.gajiTertinggi)}`
              : undefined
          }
        />
        <Kpi
          label="Formasi 1 kursi"
          value={
            a.formasi ? `${Math.round((a.satuKursi / a.formasi) * 100)}%` : '—'
          }
          hint={`${fmtNumber(a.satuKursi)} formasi`}
        />
        <Kpi
          label="Formasi khusus"
          value={fmtNumber(a.khusus)}
          hint="Papua, disabilitas, lulusan terbaik"
        />
      </div>

      {notes.length > 0 && (
        <section className="fc-panel fc-pad fc-insights">
          <h2 className="fc-panel-title">
            Sorotan{filtered ? ' (sesuai filter)' : ''}
          </h2>
          <ul>
            {notes.map((text) => (
              <li key={text}>{text}</li>
            ))}
          </ul>
        </section>
      )}

      {a.formasi > 0 && (
        <Row gutter={[16, 16]}>
          <Col xs={24} xl={14}>
            <ChartCard
              title="Kebutuhan per instansi"
              option={hBar(a.instansi, 12, {
                compact,
                title: false,
                labelWidth: 210
              })}
              height={380}
            />
          </Col>
          <Col xs={24} xl={10}>
            <ChartCard
              title="Jenis formasi"
              option={donut(a.jenis, 'kebutuhan')}
              height={380}
            />
          </Col>
          <Col xs={24} xl={12}>
            <ChartCard
              title={
                wilayahView === 'wilayah'
                  ? 'Sebaran wilayah'
                  : 'Provinsi terbanyak'
              }
              extra={
                <Segmented
                  size="small"
                  value={wilayahView}
                  onChange={(v) => setWilayahView(v as 'wilayah' | 'provinsi')}
                  options={[
                    { label: 'Wilayah', value: 'wilayah' },
                    { label: 'Provinsi', value: 'provinsi' }
                  ]}
                />
              }
              option={
                wilayahView === 'wilayah'
                  ? hBar(a.wilayah, 6, {
                      compact,
                      color: COLORS.NAVY,
                      title: false
                    })
                  : hBar(a.provinsi, 15, {
                      compact,
                      color: COLORS.NAVY,
                      title: false
                    })
              }
              height={360}
              empty={wilayahView === 'provinsi' && !a.provinsi.length}
              emptyText="Lokasi formasi ini tidak menyebut provinsi"
            />
          </Col>
          <Col hidden={compact && !allCharts} xs={24} xl={12}>
            <ChartCard
              title="Tingkat pendidikan"
              option={hBar(a.pendidikan, 10, {
                compact,
                color: COLORS.AMBER,
                title: false
              })}
              height={360}
            />
          </Col>
          <Col hidden={compact && !allCharts} xs={24} xl={12}>
            <ChartCard
              title="Jabatan paling dibutuhkan"
              option={hBar(a.jabatan, 12, { compact, labelWidth: 220 })}
              height={420}
            />
          </Col>
          <Col hidden={compact && !allCharts} xs={24} xl={12}>
            <ChartCard
              title="Jurusan paling banyak diterima"
              option={hBar(a.jurusan, 12, {
                compact,
                color: COLORS.GREEN,
                title: false,
                labelWidth: 220
              })}
              height={420}
            />
          </Col>
          <Col hidden={compact && !allCharts} xs={24} lg={12} xl={8}>
            <ChartCard
              title="Penghasilan maksimum per bulan (Rp)"
              option={vBar(a.gaji, COLORS.GREEN)}
              height={300}
              empty={!a.gaji.length}
            />
          </Col>
          <Col hidden={compact && !allCharts} xs={24} lg={12} xl={8}>
            <ChartCard
              title="Jumlah kursi per formasi"
              option={vBar(a.kursi, COLORS.BLUE)}
              height={300}
            />
          </Col>
          <Col hidden={compact && !allCharts} xs={24} lg={12} xl={8}>
            <ChartCard
              title="Batas usia maksimal"
              option={donut(a.usia, 'kebutuhan')}
              height={300}
              empty={!a.usia.length}
            />
          </Col>
        </Row>
      )}
      {compact && a.formasi > 0 && (
        <Button block onClick={() => setAllCharts((v) => !v)}>
          {allCharts
            ? 'Sembunyikan grafik lainnya'
            : 'Tampilkan 6 grafik lainnya'}
        </Button>
      )}

      <ResultList
        data={data}
        indices={indices}
        highlight={highlight}
        onOpen={setOpen}
      />

      <Alert
        type="info"
        showIcon
        message="Catatan"
        description="Data disalin otomatis dari SSCASN BKN dan diperbarui berkala. Pembagian wilayah dan provinsi dibaca dari nama lokasi, sehingga formasi kantor pusat atau lintas provinsi masuk “Pusat / lintas wilayah”. Pendaftaran dan informasi resmi hanya di sscasn.bkn.go.id."
      />

      <DetailDrawer
        data={data}
        index={open}
        highlight={highlight}
        onClose={() => setOpen(undefined)}
      />
    </div>
  );
};

export default FormasiCPNSExplorer;
