import { useEffect, useState } from 'react';
import { Alert, Button, Descriptions, Drawer, Grid, Skeleton, Tag } from 'antd';
import { ExportOutlined } from '@ant-design/icons';
import {
  COL,
  FLAG_DISABILITAS,
  FLAG_STR,
  StaleDataError,
  getCPNSDetail,
  type CPNSData,
  type CPNSDetail
} from '../../api/cpns';
import { fmtNumber, fmtRupiahFull, titleCase } from './analytics';

type Props = {
  data: CPNSData;
  index?: number;
  highlight: Set<number>;
  onClose: () => void;
};

/** One formation, opened: everything BKN lists for it. */
const DetailDrawer = ({ data, index, highlight, onClose }: Props) => {
  const screens = Grid.useBreakpoint();
  const [detail, setDetail] = useState<CPNSDetail>();
  const [error, setError] = useState<string>();

  useEffect(() => {
    if (index === undefined) return;
    setDetail(undefined);
    setError(undefined);
    getCPNSDetail(index, data.version)
      .then(setDetail)
      .catch((err) =>
        setError(
          err instanceof StaleDataError
            ? 'Data formasi baru saja diperbarui. Daftar sedang dimuat ulang, silakan buka lagi.'
            : 'Detail formasi gagal dimuat. Coba lagi.'
        )
      );
  }, [index, data.version]);

  const row = index !== undefined ? data.rows[index] : undefined;
  const d = data.dict;
  const majors = row ? row[COL.jurusan].map((m) => d.jurusan[m]) : [];

  return (
    <Drawer
      open={index !== undefined}
      onClose={onClose}
      width={screens.md ? 640 : '100%'}
      title={row ? titleCase(d.jabatan[row[COL.jabatan]]) : ''}
      className="fc-drawer"
      destroyOnClose
    >
      {row && (
        <>
          <div className="fc-detail-head">
            <div className="fc-detail-instansi">
              {d.instansi[row[COL.instansi]]}
            </div>
            <div className="fc-detail-tags">
              <Tag color="blue">{titleCase(d.jenis[row[COL.jenis]])}</Tag>
              {row[COL.flags] & FLAG_DISABILITAS ? (
                <Tag color="green">Terbuka untuk disabilitas</Tag>
              ) : null}
              {row[COL.flags] & FLAG_STR ? (
                <Tag color="orange">Wajib STR</Tag>
              ) : null}
            </div>
            <div className="fc-detail-stats">
              <div>
                <strong>{fmtNumber(row[COL.kebutuhan])}</strong>
                <span>kebutuhan</span>
              </div>
              <div>
                <strong>
                  {row[COL.gajiMax]
                    ? `${fmtRupiahFull(row[COL.gajiMin])} – ${fmtRupiahFull(row[COL.gajiMax])}`
                    : '—'}
                </strong>
                <span>penghasilan per bulan</span>
              </div>
            </div>
          </div>

          {error && (
            <Alert
              type="warning"
              showIcon
              message={error}
              style={{ marginBottom: 16 }}
            />
          )}

          <Descriptions
            column={1}
            size="small"
            bordered
            className="fc-detail-desc"
          >
            <Descriptions.Item label="Lokasi">
              {detail ? detail.lokasi : d.unit[row[COL.unit]]}
            </Descriptions.Item>
            <Descriptions.Item label="Wilayah">
              {row[COL.provinsi] >= 0
                ? `${d.provinsi[row[COL.provinsi]]} · `
                : ''}
              {d.wilayah[row[COL.wilayah]]}
            </Descriptions.Item>
            <Descriptions.Item label="Pendidikan">
              {row[COL.pendidikan].map((p) => d.pendidikan[p]).join(', ') ||
                '—'}
            </Descriptions.Item>
            <Descriptions.Item label="Usia">
              {detail?.usia_min ? `${detail.usia_min}–` : 'maks. '}
              {row[COL.usiaMax] || '—'} tahun
            </Descriptions.Item>
            {detail?.jabatan_kode && (
              <Descriptions.Item label="Kode jabatan">
                {detail.jabatan_kode}
              </Descriptions.Item>
            )}
          </Descriptions>

          <h4 className="fc-detail-h">
            Jurusan yang diterima ({majors.length})
          </h4>
          <div className="fc-majors">
            {majors.map((name, i) => (
              <Tag
                key={name}
                color={highlight.has(row[COL.jurusan][i]) ? 'gold' : undefined}
              >
                {name}
              </Tag>
            ))}
          </div>

          <h4 className="fc-detail-h">Uraian tugas</h4>
          {detail ? (
            <p className="fc-detail-text">
              {detail.jobdesc || 'Tidak dicantumkan.'}
            </p>
          ) : (
            !error && <Skeleton active paragraph={{ rows: 2 }} title={false} />
          )}

          <h4 className="fc-detail-h">Persyaratan dokumen</h4>
          {detail ? (
            <ol className="fc-reqs">
              {detail.persyaratan.map((r) => (
                <li key={r.nama}>
                  {r.nama} {!r.wajib && <Tag>opsional</Tag>}
                </li>
              ))}
            </ol>
          ) : (
            !error && <Skeleton active paragraph={{ rows: 3 }} title={false} />
          )}

          <Alert
            type="info"
            showIcon
            className="fc-detail-note"
            message="Pendaftaran resmi hanya melalui SSCASN BKN"
            description="Data ini disalin dari SSCASN untuk memudahkan pencarian. Selalu cek ulang syarat terbaru sebelum mendaftar."
            action={
              <Button
                size="small"
                type="primary"
                href="https://sscasn.bkn.go.id"
                target="_blank"
                rel="noopener noreferrer"
                icon={<ExportOutlined />}
              >
                SSCASN
              </Button>
            }
          />
        </>
      )}
    </Drawer>
  );
};

export default DetailDrawer;
