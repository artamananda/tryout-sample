import { useEffect, useMemo, useState } from 'react';
import { Empty, Pagination, Segmented, Tag } from 'antd';
import {
  EnvironmentOutlined,
  RightOutlined,
  TeamOutlined,
  WalletOutlined
} from '@ant-design/icons';
import { COL, FLAG_DISABILITAS, FLAG_STR, type CPNSData } from '../../api/cpns';
import { fmtNumber, fmtRupiah, titleCase } from './analytics';

type Sort = 'kebutuhan' | 'gaji' | 'jabatan';
const PAGE_SIZE = 10;

type Props = {
  data: CPNSData;
  indices: number[];
  highlight: Set<number>;
  onOpen: (index: number) => void;
};

/** The formations that pass the filters, one row each. */
const ResultList = ({ data, indices, highlight, onOpen }: Props) => {
  const [sort, setSort] = useState<Sort>('kebutuhan');
  const [page, setPage] = useState(1);
  const d = data.dict;
  // New filters start again from the first page.
  useEffect(() => setPage(1), [indices]);

  const sorted = useMemo(() => {
    const list = [...indices];
    const rows = data.rows;
    if (sort === 'kebutuhan')
      list.sort((a, b) => rows[b][COL.kebutuhan] - rows[a][COL.kebutuhan]);
    if (sort === 'gaji')
      list.sort((a, b) => rows[b][COL.gajiMax] - rows[a][COL.gajiMax]);
    if (sort === 'jabatan')
      list.sort((a, b) =>
        d.jabatan[rows[a][COL.jabatan]].localeCompare(
          d.jabatan[rows[b][COL.jabatan]]
        )
      );
    return list;
  }, [indices, sort, data, d]);

  const last = Math.max(1, Math.ceil(sorted.length / PAGE_SIZE));
  const current = Math.min(page, last);
  const pageItems = sorted.slice(
    (current - 1) * PAGE_SIZE,
    current * PAGE_SIZE
  );

  return (
    <section className="fc-panel">
      <header className="fc-panel-head">
        <div>
          <h2 className="fc-panel-title">Daftar formasi</h2>
          <span className="fc-muted">
            {fmtNumber(indices.length)} formasi cocok
          </span>
        </div>
        <Segmented
          value={sort}
          onChange={(v) => {
            setSort(v as Sort);
            setPage(1);
          }}
          options={[
            { label: 'Kebutuhan terbanyak', value: 'kebutuhan' },
            { label: 'Gaji tertinggi', value: 'gaji' },
            { label: 'A–Z', value: 'jabatan' }
          ]}
        />
      </header>
      {pageItems.length ? (
        <ul className="fc-results">
          {pageItems.map((index) => {
            const row = data.rows[index];
            const majors = row[COL.jurusan];
            const matched = majors.filter((m) => highlight.has(m));
            return (
              <li key={index}>
                <button
                  type="button"
                  className="fc-result"
                  onClick={() => onOpen(index)}
                >
                  <div className="fc-result-main">
                    <div className="fc-result-title">
                      {titleCase(d.jabatan[row[COL.jabatan]])}
                    </div>
                    <div className="fc-result-sub">
                      {d.instansi[row[COL.instansi]]}
                    </div>
                    <div className="fc-result-meta">
                      <span>
                        <EnvironmentOutlined />{' '}
                        {titleCase(d.unit[row[COL.unit]])}
                        {row[COL.provinsi] >= 0
                          ? `, ${d.provinsi[row[COL.provinsi]]}`
                          : ''}
                      </span>
                    </div>
                    <div className="fc-result-tags">
                      {row[COL.pendidikan].slice(0, 3).map((p) => (
                        <Tag key={p}>{d.pendidikan[p]}</Tag>
                      ))}
                      {d.jenis[row[COL.jenis]].toUpperCase() !== 'UMUM' && (
                        <Tag color="blue">
                          {titleCase(d.jenis[row[COL.jenis]])}
                        </Tag>
                      )}
                      {row[COL.flags] & FLAG_DISABILITAS ? (
                        <Tag color="green">Disabilitas</Tag>
                      ) : null}
                      {row[COL.flags] & FLAG_STR ? (
                        <Tag color="orange">STR</Tag>
                      ) : null}
                      {matched.length > 0 && (
                        <Tag color="gold">
                          Cocok: {d.jurusan[matched[0]]}
                          {matched.length > 1 ? ` +${matched.length - 1}` : ''}
                        </Tag>
                      )}
                    </div>
                  </div>
                  <div className="fc-result-side">
                    <span className="fc-result-num">
                      <TeamOutlined /> {fmtNumber(row[COL.kebutuhan])}
                      <small>kebutuhan</small>
                    </span>
                    {row[COL.gajiMax] > 0 && (
                      <span className="fc-result-pay">
                        <WalletOutlined /> {fmtRupiah(row[COL.gajiMin])}–
                        {fmtRupiah(row[COL.gajiMax])}
                      </span>
                    )}
                    <RightOutlined className="fc-result-arrow" />
                  </div>
                </button>
              </li>
            );
          })}
        </ul>
      ) : (
        <div className="fc-empty">
          <Empty description="Tidak ada formasi yang cocok. Coba longgarkan filternya." />
        </div>
      )}
      {sorted.length > PAGE_SIZE && (
        <div className="fc-pager">
          <Pagination
            current={current}
            pageSize={PAGE_SIZE}
            total={sorted.length}
            showSizeChanger={false}
            onChange={(p) => {
              setPage(p);
              document
                .querySelector('.fc-results')
                ?.scrollIntoView({ behavior: 'smooth', block: 'start' });
            }}
          />
        </div>
      )}
    </section>
  );
};

export default ResultList;
