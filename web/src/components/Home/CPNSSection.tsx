import { Suspense, lazy, useEffect, useRef, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { getCPNSSummary, type CPNSSummary } from '../../api/cpns';
import './CPNSSection.css';

// Charts and the formation list are loaded only when the visitor gets near
// the section, so the rest of the landing page stays light.
const Explorer = lazy(() => import('../FormasiCPNS/Explorer'));

const fmt = (n: number) => new Intl.NumberFormat('id-ID').format(n);
const juta = (n: number) =>
  `Rp${(n / 1_000_000).toLocaleString('id-ID', { maximumFractionDigits: 1 })} jt`;

const FILTER_KEYS = [
  'q',
  'jurusan',
  'pendidikan',
  'instansi',
  'wilayah',
  'provinsi',
  'jenis',
  'usia',
  'gaji',
  'disabilitas',
  'tanpa_str'
];

/** Quick numbers shown until the full explorer is loaded. */
const SummaryStrip = ({ summary }: { summary?: CPNSSummary | null }) => (
  <div className="cp-stats" aria-busy={!summary}>
    {[
      {
        label: 'Total kebutuhan',
        value: summary ? fmt(summary.total_kebutuhan) : ''
      },
      { label: 'Formasi', value: summary ? fmt(summary.total_formasi) : '' },
      { label: 'Instansi', value: summary ? fmt(summary.total_instansi) : '' },
      {
        label: 'Jurusan diterima',
        value: summary ? fmt(summary.total_jurusan) : ''
      },
      {
        label: 'Penghasilan / bulan',
        value: summary
          ? `${juta(summary.gaji_min)} – ${juta(summary.gaji_max)}`
          : ''
      }
    ].map((stat, i) => (
      <div key={stat.label} className={`cp-stat${i === 0 ? ' is-main' : ''}`}>
        {summary ? (
          <strong>{stat.value}</strong>
        ) : (
          <span className="cp-skel cp-skel-num" />
        )}
        <span>{stat.label}</span>
      </div>
    ))}
  </div>
);

/** Landing section: CPNS 2026 formations with filters, charts and the full list. */
export const CPNSSection = () => {
  const location = useLocation();
  const ref = useRef<HTMLElement>(null);
  const [summary, setSummary] = useState<CPNSSummary | null>();
  // Open straight away for a shared link with filters or #formasi-cpns.
  const linked =
    location.hash === '#formasi-cpns' ||
    FILTER_KEYS.some((key) => new URLSearchParams(location.search).has(key));
  const [load, setLoad] = useState(linked);

  useEffect(() => {
    getCPNSSummary()
      .then(setSummary)
      .catch(() => setSummary(null));
  }, []);

  useEffect(() => {
    if (load || !ref.current) return;
    if (typeof IntersectionObserver === 'undefined') {
      setLoad(true);
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => entries.some((e) => e.isIntersecting) && setLoad(true),
      { rootMargin: '600px 0px' }
    );
    observer.observe(ref.current);
    return () => observer.disconnect();
  }, [load]);

  // No data at all on the server: leave the section out.
  if (summary === null && !load) return null;

  return (
    <section id="formasi-cpns" className="cp-section" ref={ref}>
      <div className="container">
        <div className="cp-head">
          <span className="cp-eyebrow">Seleksi CASN 2026</span>
          <h2>Formasi CPNS 2026</h2>
          <p>
            Lihat peta lengkap formasi CPNS 2026: instansi, jabatan, jurusan
            yang diterima, sebaran wilayah, hingga kisaran penghasilan, langsung
            dari data SSCASN BKN. Cari formasi yang cocok dengan jurusan dan
            usiamu.
          </p>
        </div>
        {load ? (
          <Suspense fallback={<SummaryStrip summary={summary} />}>
            <Explorer />
          </Suspense>
        ) : (
          <SummaryStrip summary={summary} />
        )}
      </div>
    </section>
  );
};
