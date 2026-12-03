import { useEffect, useState } from "react";
import { Alert, Button, Card, Descriptions, Space, Tag, Typography, message } from "antd";
import { CheckCircleFilled, ExportOutlined, SyncOutlined } from "@ant-design/icons";
import dayjs from "dayjs";
import PageHeader from "../../components/kit/PageHeader";
import { apiGetCPNSStatus, apiRefreshCPNS, type CPNSStatus } from "../../api/cpns";
import { getErrorMessage } from "../../helpers/errorHandler";

const { Paragraph } = Typography;
const fmt = (n: number) => new Intl.NumberFormat("id-ID").format(n);
const when = (t?: string | null) => (t ? dayjs(t).locale("id").format("D MMM YYYY, HH:mm") : "-");

/** Status of the CPNS 2026 formation data and a manual refresh. */
const FormasiCPNSScreen = () => {
  const [status, setStatus] = useState<CPNSStatus>();
  const [refreshing, setRefreshing] = useState(false);

  const load = () =>
    apiGetCPNSStatus()
      .then(setStatus)
      .catch((err) => message.error(getErrorMessage(err)));
  useEffect(() => {
    load();
  }, []);

  const refresh = async () => {
    setRefreshing(true);
    try {
      const next = await apiRefreshCPNS();
      setStatus(next);
      message.success(next.version === status?.version ? "Data sudah yang terbaru, tidak ada perubahan" : "Data formasi diperbarui");
    } catch (err) {
      message.error(getErrorMessage(err));
      load();
    } finally {
      setRefreshing(false);
    }
  };

  const webUrl = import.meta.env.VITE_WEB_URL;

  return (
    <div className="tl-page">
      <PageHeader
        title="Formasi CPNS 2026"
        subtitle="Data formasi dari SSCASN BKN untuk section Formasi CPNS 2026 di landing page."
        extra={
          <Space wrap>
            {webUrl && (
              <Button icon={<ExportOutlined />} href={`${webUrl}/#formasi-cpns`} target="_blank">
                Lihat halaman
              </Button>
            )}
            <Button type="primary" icon={<SyncOutlined spin={refreshing} />} loading={refreshing} onClick={refresh}>
              Perbarui sekarang
            </Button>
          </Space>
        }
      />
      {status?.last_error && (
        <Alert
          type="warning"
          showIcon
          message="Pembaruan terakhir gagal"
          description={`${status.last_error}. Peserta tetap melihat data terakhir yang berhasil diambil.`}
        />
      )}
      <Card className="tl-card" loading={!status}>
        {status && (
          <Descriptions column={{ xs: 1, md: 2 }} bordered size="middle">
            <Descriptions.Item label="Status">
              {status.ready ? (
                <Tag icon={<CheckCircleFilled />} color="success">
                  Tersedia
                </Tag>
              ) : (
                <Tag color="warning">Belum ada data</Tag>
              )}
              {status.refreshing && (
                <Tag icon={<SyncOutlined spin />} color="processing">
                  Sedang diperbarui
                </Tag>
              )}
            </Descriptions.Item>
            <Descriptions.Item label="Diambil dari BKN">{when(status.fetched_at)}</Descriptions.Item>
            <Descriptions.Item label="Jumlah formasi">{fmt(status.total_formasi)}</Descriptions.Item>
            <Descriptions.Item label="Total kebutuhan">{fmt(status.total_kebutuhan)}</Descriptions.Item>
            <Descriptions.Item label="Versi data">{status.version || "-"}</Descriptions.Item>
            <Descriptions.Item label="Ukuran untuk browser">
              {fmt(Math.round(status.data_gzip_bytes / 1024))} KB (terkompresi)
            </Descriptions.Item>
            <Descriptions.Item label="Percobaan terakhir">{when(status.last_attempt_at)}</Descriptions.Item>
            <Descriptions.Item label="Sumber">
              <Paragraph copyable={{ text: status.source_url }} style={{ margin: 0 }} ellipsis>
                {status.source_url}
              </Paragraph>
            </Descriptions.Item>
          </Descriptions>
        )}
      </Card>
      <Alert
        type="info"
        showIcon
        message="Cara kerja"
        description="Server mengambil data dari BKN otomatis setiap 6 jam dan menyimpan salinannya, jadi halaman tetap tampil walau BKN sedang down. Browser peserta menyimpan data di perangkat dan hanya mengunduh ulang bila versinya berubah. Tombol Perbarui sekarang mengambil data saat itu juga (±10–30 detik)."
      />
    </div>
  );
};

export default FormasiCPNSScreen;
