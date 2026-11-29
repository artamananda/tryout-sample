import { useEffect, useMemo, useRef, useState } from "react";
import {
  Alert,
  Button,
  Card,
  Checkbox,
  Col,
  Empty,
  Form,
  Input,
  Modal,
  Radio,
  Row,
  Select,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from "antd";
import type { TableProps } from "antd";
import { BellOutlined, MailOutlined, NotificationOutlined, SendOutlined, TeamOutlined } from "@ant-design/icons";
import ReactQuill from "react-quill";
import "react-quill/dist/quill.snow.css";
import dayjs from "dayjs";
import { useLocation, useSearchParams } from "react-router-dom";
import PageHeader from "../../components/kit/PageHeader";
import WeeklyReportScreen from "../ProgramOps/WeeklyReport";
import {
  apiGetBlasts,
  apiPreviewBlast,
  apiPreviewBlastEmail,
  apiSendBlast,
  apiSendBlastTestEmail,
  type Blast,
  type BlastRequest,
} from "../../api/blast";
import { apiGetPrograms } from "../../api/programOps";
import { apiGetProgramPackages } from "../../api/package";
import type { PackageProps } from "../../types/package.type";
import { getErrorMessage } from "../../helpers/errorHandler";
import "./Blast.css";

const { Text } = Typography;

const QUILL_MODULES = {
  toolbar: [["bold", "italic", "underline"], [{ list: "ordered" }, { list: "bullet" }], ["link"], ["clean"]],
};

const EMPTY_FORM: BlastRequest = {
  title: "",
  message: "",
  link_url: "",
  link_label: "",
  email_subject: "",
  channels: ["web"],
  audience: "all",
  program_id: undefined,
  package_codes: [],
};

const htmlToText = (html: string) => {
  const div = document.createElement("div");
  div.innerHTML = html.replace(/<\/(p|li|div)>|<br\s*\/?>/gi, "\n");
  return (div.textContent || "").replace(/\n{3,}/g, "\n\n").trim();
};

/** Compose and send a blast: web notification and/or designed email. */
const ComposeBlast = ({ onSent }: { onSent: () => void }) => {
  // Other pages (e.g. Informasi) can open this form pre-filled:
  // navigate("/blast", { state: { blastDraft: {...} } }).
  const location = useLocation();
  const draft = (location.state as { blastDraft?: Partial<BlastRequest> } | null)?.blastDraft;
  const [form, setForm] = useState<BlastRequest>(() => ({ ...EMPTY_FORM, ...draft }));
  const [programs, setPrograms] = useState<{ program_id: string; name: string }[]>([]);
  const [packages, setPackages] = useState<PackageProps[]>([]);
  const [counts, setCounts] = useState<{ recipients: number; email_recipients: number }>();
  const [emailPreview, setEmailPreview] = useState<{ subject: string; html: string }>();
  const [busy, setBusy] = useState<"" | "count" | "test" | "send">("");
  const previewTimer = useRef<number>();

  const set = <K extends keyof BlastRequest>(key: K, value: BlastRequest[K]) => {
    setForm((current) => ({ ...current, [key]: value }));
    if (["audience", "program_id", "package_codes", "channels"].includes(key)) setCounts(undefined);
  };

  useEffect(() => {
    apiGetPrograms().then(setPrograms).catch(() => setPrograms([]));
  }, []);

  useEffect(() => {
    setPackages([]);
    if (form.audience === "program" && form.program_id) {
      apiGetProgramPackages(form.program_id).then(setPackages).catch(() => setPackages([]));
    }
  }, [form.audience, form.program_id]);

  const sendsEmail = form.channels.includes("email");

  // Rendered by the server with the real email template.
  useEffect(() => {
    if (!sendsEmail) return;
    window.clearTimeout(previewTimer.current);
    previewTimer.current = window.setTimeout(() => {
      apiPreviewBlastEmail(form).then(setEmailPreview).catch(() => undefined);
    }, 500);
    return () => window.clearTimeout(previewTimer.current);
  }, [form, sendsEmail]);

  const messageText = useMemo(() => htmlToText(form.message), [form.message]);

  const countRecipients = async () => {
    try {
      setBusy("count");
      setCounts(await apiPreviewBlast(form));
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setBusy("");
    }
  };

  const sendTest = async () => {
    try {
      setBusy("test");
      const result = await apiSendBlastTestEmail(form);
      message.success(`Email tes dikirim ke ${result.sent_to}`);
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setBusy("");
    }
  };

  const send = async () => {
    let preview = counts;
    try {
      setBusy("count");
      preview = await apiPreviewBlast(form);
      setCounts(preview);
    } catch (err) {
      message.error(getErrorMessage(err));
      return;
    } finally {
      setBusy("");
    }
    const channels = [form.channels.includes("web") && "notifikasi web", sendsEmail && "email"].filter(Boolean).join(" dan ");
    Modal.confirm({
      title: "Kirim blast sekarang?",
      icon: <SendOutlined />,
      content: (
        <>
          <p style={{ marginBottom: 4 }}>
            <b>{form.title}</b> akan dikirim lewat {channels} ke <b>{preview?.recipients ?? 0} peserta</b>
            {sendsEmail ? ` (${preview?.email_recipients ?? 0} punya email).` : "."}
          </p>
          <Text type="secondary">Blast yang sudah terkirim tidak bisa ditarik kembali.</Text>
        </>
      ),
      okText: "Kirim",
      cancelText: "Batal",
      onOk: async () => {
        try {
          setBusy("send");
          await apiSendBlast(form);
          message.success(sendsEmail ? "Blast dikirim. Email terkirim bertahap di latar belakang." : "Blast terkirim.");
          setForm(EMPTY_FORM);
          setCounts(undefined);
          onSent();
        } catch (err) {
          message.error(getErrorMessage(err));
        } finally {
          setBusy("");
        }
      },
    });
  };

  const ready = form.title.trim() && messageText && form.channels.length && (form.audience === "all" || form.program_id);

  return (
    <Row gutter={[16, 16]}>
      <Col xs={24} xl={13}>
        <Card className="tl-card" title="Tulis pesan">
          <Form layout="vertical" requiredMark="optional">
            <Form.Item label="Kirim lewat" required>
              <Checkbox.Group
                value={form.channels}
                onChange={(value) => set("channels", value as BlastRequest["channels"])}
                options={[
                  { label: <span><BellOutlined /> Notifikasi web</span>, value: "web" },
                  { label: <span><MailOutlined /> Email</span>, value: "email" },
                ]}
              />
            </Form.Item>
            <Form.Item label="Penerima" required>
              <Radio.Group value={form.audience} onChange={(event) => set("audience", event.target.value)}>
                <Radio value="all">Semua peserta</Radio>
                <Radio value="program">Peserta satu program</Radio>
              </Radio.Group>
              {form.audience === "program" && (
                <Space direction="vertical" style={{ width: "100%", marginTop: 12 }}>
                  <Select
                    showSearch
                    optionFilterProp="label"
                    placeholder="Pilih program"
                    value={form.program_id}
                    onChange={(value) => {
                      set("program_id", value);
                      set("package_codes", []);
                    }}
                    options={programs.map((program) => ({ value: program.program_id, label: program.name }))}
                  />
                  <Select
                    mode="multiple"
                    allowClear
                    placeholder="Semua paket (atau pilih paket tertentu)"
                    value={form.package_codes}
                    onChange={(value) => set("package_codes", value)}
                    options={packages.map((pkg) => ({ value: pkg.code, label: pkg.name }))}
                    disabled={!form.program_id}
                  />
                </Space>
              )}
            </Form.Item>
            <Form.Item label="Judul" required extra="Tampil sebagai judul notifikasi dan judul email. Bisa pakai {nama}.">
              <Input maxLength={150} showCount value={form.title} onChange={(event) => set("title", event.target.value)} placeholder="Contoh: TO 2 sudah dibuka!" />
            </Form.Item>
            <Form.Item label="Isi pesan" required extra="Tulis {nama} untuk menyapa peserta dengan namanya. Notifikasi web memakai versi teksnya.">
              <ReactQuill theme="snow" value={form.message} onChange={(value) => set("message", value)} modules={QUILL_MODULES} />
            </Form.Item>
            <Row gutter={12}>
              <Col xs={24} md={14}>
                <Form.Item label="Link (opsional)" extra="Halaman web, mis. /paket atau /tryout, atau alamat https://">
                  <Input value={form.link_url} onChange={(event) => set("link_url", event.target.value)} placeholder="/tryout" />
                </Form.Item>
              </Col>
              <Col xs={24} md={10}>
                <Form.Item label="Teks tombol email">
                  <Input maxLength={60} value={form.link_label} onChange={(event) => set("link_label", event.target.value)} placeholder="Buka TELISIK" />
                </Form.Item>
              </Col>
            </Row>
            {sendsEmail && (
              <Form.Item label="Subject email (opsional)" extra="Kosongkan untuk memakai judul.">
                <Input maxLength={150} showCount value={form.email_subject} onChange={(event) => set("email_subject", event.target.value)} />
              </Form.Item>
            )}

            {counts && (
              <Alert
                style={{ marginBottom: 16 }}
                type={counts.recipients ? "info" : "warning"}
                showIcon
                icon={<TeamOutlined />}
                message={
                  counts.recipients
                    ? `${counts.recipients} peserta akan menerima blast ini${sendsEmail ? `, ${counts.email_recipients} di antaranya lewat email` : ""}.`
                    : "Tidak ada peserta yang cocok dengan target ini."
                }
              />
            )}
            <Space wrap>
              <Button icon={<TeamOutlined />} loading={busy === "count"} onClick={countRecipients} disabled={form.audience === "program" && !form.program_id}>
                Hitung penerima
              </Button>
              {sendsEmail && (
                <Button icon={<MailOutlined />} loading={busy === "test"} onClick={sendTest} disabled={!ready}>
                  Kirim tes ke email saya
                </Button>
              )}
              <Button type="primary" icon={<SendOutlined />} loading={busy === "send"} onClick={send} disabled={!ready}>
                Kirim blast
              </Button>
            </Space>
          </Form>
        </Card>
      </Col>

      <Col xs={24} xl={11}>
        <Card className="tl-card" title="Pratinjau">
          <Tabs
            items={[
              {
                key: "web",
                label: <span><BellOutlined /> Notifikasi web</span>,
                children: (
                  <div className="blast-web-preview">
                    <span className="blast-web-preview-icon">
                      <NotificationOutlined />
                    </span>
                    <div style={{ minWidth: 0 }}>
                      <div style={{ fontWeight: 700 }}>{(form.title || "Judul pesan").replace(/\{nama\}/g, "Budi Santoso")}</div>
                      <div style={{ color: "#475569", fontSize: 13, whiteSpace: "pre-line" }}>
                        {(messageText || "Isi pesan akan tampil di sini.").replace(/\{nama\}/g, "Budi Santoso").slice(0, 500)}
                      </div>
                      <div style={{ color: "#64748b", fontSize: 12 }}>baru saja{form.link_url ? ` · membuka ${form.link_url}` : ""}</div>
                    </div>
                  </div>
                ),
              },
              {
                key: "email",
                label: <span><MailOutlined /> Email</span>,
                disabled: !sendsEmail,
                children: emailPreview ? (
                  <>
                    <Text type="secondary">Subject: </Text>
                    <Text strong>{emailPreview.subject}</Text>
                    <iframe title="Pratinjau email" srcDoc={emailPreview.html} sandbox="" className="blast-email-preview" />
                  </>
                ) : (
                  <Empty description="Pilih saluran email untuk melihat pratinjau." />
                ),
              },
            ]}
          />
          <Text type="secondary" style={{ fontSize: 12 }}>
            Pratinjau memakai nama contoh "Budi Santoso".
          </Text>
        </Card>
      </Col>
    </Row>
  );
};

const STATUS: Record<Blast["status"], { color: string; label: string }> = {
  SENDING: { color: "processing", label: "Mengirim" },
  SENT: { color: "success", label: "Terkirim" },
  FAILED: { color: "error", label: "Gagal" },
};

/** Sent blasts with delivery counts; refreshes while emails are going out. */
const BlastHistory = ({ refreshKey }: { refreshKey: number }) => {
  const [blasts, setBlasts] = useState<Blast[]>([]);
  const [programs, setPrograms] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);

  const load = () =>
    apiGetBlasts()
      .then(setBlasts)
      .catch((err) => message.error(getErrorMessage(err)))
      .finally(() => setLoading(false));

  useEffect(() => {
    load();
    apiGetPrograms()
      .then((list) => setPrograms(Object.fromEntries(list.map((p) => [p.program_id, p.name]))))
      .catch(() => undefined);
  }, [refreshKey]);

  const sending = blasts.some((blast) => blast.status === "SENDING");
  useEffect(() => {
    if (!sending) return;
    const timer = window.setInterval(load, 5000);
    return () => window.clearInterval(timer);
  }, [sending]);

  const columns: TableProps<Blast>["columns"] = [
    { title: "Dikirim", key: "created_at", width: 160, render: (_, b) => dayjs(b.created_at).locale("id").format("D MMM YYYY HH:mm") },
    { title: "Judul", dataIndex: "title", key: "title", width: 260, ellipsis: true },
    {
      title: "Saluran",
      key: "channels",
      width: 150,
      render: (_, b) => (
        <Space size={4}>
          {b.channels.map((channel) => (
            <Tag key={channel} icon={channel === "web" ? <BellOutlined /> : <MailOutlined />} style={{ margin: 0 }}>
              {channel === "web" ? "Web" : "Email"}
            </Tag>
          ))}
        </Space>
      ),
    },
    {
      title: "Penerima",
      key: "audience",
      width: 240,
      render: (_, b) =>
        b.audience === "all" ? (
          "Semua peserta"
        ) : (
          <span>
            {programs[b.program_id || ""] || "Program"}
            {b.package_codes?.length ? <Text type="secondary"> · {b.package_codes.join(", ")}</Text> : null}
          </span>
        ),
    },
    { title: "Jumlah", dataIndex: "recipients", key: "recipients", width: 90, align: "center" },
    { title: "Web", key: "web", width: 80, align: "center", render: (_, b) => (b.channels.includes("web") ? b.web_sent : "-") },
    {
      title: "Email",
      key: "email",
      width: 130,
      align: "center",
      render: (_, b) =>
        b.channels.includes("email") ? (
          <span>
            {b.email_sent}
            {b.email_failed ? <Text type="danger"> · {b.email_failed} gagal</Text> : null}
          </span>
        ) : (
          "-"
        ),
    },
    { title: "Status", key: "status", width: 120, render: (_, b) => <Tag color={STATUS[b.status].color}>{STATUS[b.status].label}</Tag> },
  ];

  return (
    <Card className="tl-card" bodyStyle={{ padding: 0 }}>
      <Table rowKey="blast_id" columns={columns} dataSource={blasts} loading={loading} scroll={{ x: "max-content" }} pagination={{ pageSize: 20, hideOnSinglePage: true }} />
    </Card>
  );
};

/** Blast & notifications: compose, history, and the automatic weekly email. */
const BlastScreen = () => {
  const [params, setParams] = useSearchParams();
  const [refreshKey, setRefreshKey] = useState(0);
  const tab = params.get("tab") || "compose";

  return (
    <div className="tl-page">
      <PageHeader title="Blast & Notifikasi" subtitle="Kirim pengumuman ke peserta lewat notifikasi web dan email berdesain TELISIK." />
      <Tabs
        activeKey={tab}
        onChange={(key) => setParams({ tab: key })}
        items={[
          {
            key: "compose",
            label: <span><SendOutlined /> Kirim Blast</span>,
            children: (
              <ComposeBlast
                onSent={() => {
                  setRefreshKey((key) => key + 1);
                  setParams({ tab: "history" });
                }}
              />
            ),
          },
          { key: "history", label: "Riwayat", children: <BlastHistory refreshKey={refreshKey} /> },
          { key: "weekly", label: <span><MailOutlined /> Email Progres Mingguan</span>, children: <WeeklyReportScreen /> },
        ]}
      />
    </div>
  );
};

export default BlastScreen;
