import { useEffect, useState } from "react";
import { AutoComplete, Button, Card, DatePicker, Dropdown, Form, Input, Modal, Space, Switch, Table, Tag, Typography, message } from "antd";
import type { TableProps } from "antd";
import { ExportOutlined, MoreOutlined, PlusOutlined, PushpinFilled, SendOutlined } from "@ant-design/icons";
import { useNavigate } from "react-router-dom";
import dayjs, { type Dayjs } from "dayjs";
import PageHeader from "../../components/kit/PageHeader";
import {
  apiCreateInformation,
  apiDeleteInformation,
  apiGetInformation,
  apiUpdateInformation,
  type InformationInput,
  type InformationPost,
} from "../../api/information";
import { getErrorMessage } from "../../helpers/errorHandler";

const { Text, Paragraph } = Typography;

/** Categories offered even before any post uses them. */
const DEFAULT_CATEGORIES = ["Formasi", "Informasi Umum", "Jadwal Seleksi", "Pengumuman"];

type FormValues = Omit<InformationInput, "published_at"> & { published_at?: Dayjs };

const escapeHtml = (text: string) =>
  text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

/** Draft for the Blast page announcing a post (web notification + email). */
const blastDraftFor = (post: InformationPost) => {
  const description = post.description.trim();
  return {
    title: `Informasi baru: ${post.title}`.slice(0, 150),
    email_subject: `Informasi baru dari TELISIK: ${post.title}`.slice(0, 150),
    message:
      `<p>Halo {nama},</p>` +
      `<p>Ada informasi baru untukmu: <strong>${escapeHtml(post.title)}</strong>.</p>` +
      (description ? `<p>${escapeHtml(description).replace(/\n/g, "<br>")}</p>` : "") +
      `<p>Buka halaman Informasi TELISIK untuk melihat dokumennya.</p>`,
    link_url: `/informasi/${post.slug}`,
    link_label: "Lihat informasi",
    channels: ["web", "email"],
  };
};

/** Documents for the web's Informasi page (Google Drive links, ...). */
const InformationScreen = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm<FormValues>();
  const [items, setItems] = useState<InformationPost[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<InformationPost | "new">();
  const [saving, setSaving] = useState(false);

  const load = () => {
    setLoading(true);
    apiGetInformation()
      .then((data) => {
        setItems(data.items);
        setCategories(data.categories);
      })
      .catch((err) => message.error(getErrorMessage(err)))
      .finally(() => setLoading(false));
  };
  useEffect(load, []);

  const open = (post: InformationPost | "new") => {
    setEditing(post);
    const current = post === "new" ? undefined : post;
    form.setFieldsValue({
      title: current?.title || "",
      slug: current?.slug || "",
      category: current?.category || "",
      description: current?.description || "",
      link_url: current?.link_url || "",
      link_label: current?.link_label || "",
      is_pinned: current?.is_pinned ?? false,
      is_published: current?.is_published ?? true,
      published_at: current ? dayjs(current.published_at) : dayjs(),
    });
  };

  const toInput = (values: FormValues): InformationInput => ({
    ...values,
    slug: (values.slug || "").trim(),
    category: values.category || "",
    description: values.description || "",
    link_label: values.link_label || "",
    published_at: values.published_at ? values.published_at.toISOString() : "",
  });

  const offerBlast = (post: InformationPost) =>
    Modal.confirm({
      title: "Informasi tersimpan. Kirim blast ke peserta?",
      content: "Form Blast akan terbuka dengan judul, isi, dan link ke informasi ini sudah terisi. Kamu masih bisa mengubah isi dan penerimanya sebelum mengirim.",
      okText: "Buka form Blast",
      cancelText: "Nanti saja",
      onOk: () => navigate("/blast", { state: { blastDraft: blastDraftFor(post) } }),
    });

  const save = async () => {
    const values = await form.validateFields();
    setSaving(true);
    try {
      const isNew = editing === "new";
      const saved =
        editing === "new"
          ? await apiCreateInformation(toInput(values))
          : await apiUpdateInformation(editing!.information_id, toInput(values));
      message.success(isNew ? "Informasi ditambahkan" : "Informasi diperbarui");
      setEditing(undefined);
      load();
      if (isNew && saved.is_published) offerBlast(saved);
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const update = async (post: InformationPost, changes: Partial<InformationInput>) => {
    try {
      await apiUpdateInformation(post.information_id, {
        title: post.title,
        slug: post.slug,
        category: post.category,
        description: post.description,
        link_url: post.link_url,
        link_label: post.link_label,
        is_pinned: post.is_pinned,
        is_published: post.is_published,
        published_at: "",
        ...changes,
      });
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
    }
  };

  const remove = (post: InformationPost) =>
    Modal.confirm({
      title: "Hapus informasi?",
      content: `"${post.title}" akan hilang dari halaman Informasi.`,
      okText: "Hapus",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: async () => {
        await apiDeleteInformation(post.information_id);
        message.success("Informasi dihapus");
        load();
      },
    });

  const categoryOptions = Array.from(new Set([...DEFAULT_CATEGORIES, ...categories])).map((value) => ({ value }));

  const columns: TableProps<InformationPost>["columns"] = [
    {
      title: "Informasi",
      key: "title",
      width: 420,
      render: (_, post) => (
        <div style={{ maxWidth: 400 }}>
          <Space size={6} wrap style={{ marginBottom: 4 }}>
            {post.is_pinned && (
              <Tag icon={<PushpinFilled />} color="blue" style={{ margin: 0 }}>
                Disematkan
              </Tag>
            )}
            {post.category && <Tag style={{ margin: 0 }}>{post.category}</Tag>}
          </Space>
          <div style={{ fontWeight: 600 }}>{post.title}</div>
          <Text type="secondary" copyable={{ text: `/informasi/${post.slug}`, tooltips: ["Salin alamat", "Disalin"] }} style={{ fontSize: 12 }}>
            /informasi/{post.slug}
          </Text>
          {post.description && (
            <Paragraph type="secondary" style={{ margin: 0, fontSize: 12 }} ellipsis={{ rows: 2, tooltip: post.description }}>
              {post.description}
            </Paragraph>
          )}
        </div>
      ),
    },
    {
      title: "Dokumen",
      key: "link",
      width: 220,
      render: (_, post) => (
        <a href={post.link_url} target="_blank" rel="noopener noreferrer" style={{ display: "inline-flex", gap: 6, alignItems: "center", maxWidth: 200 }}>
          <ExportOutlined />
          <Text ellipsis style={{ color: "inherit", maxWidth: 180 }}>
            {post.link_label || post.link_url.replace(/^https?:\/\//, "")}
          </Text>
        </a>
      ),
    },
    { title: "Tanggal", key: "date", width: 130, render: (_, post) => dayjs(post.published_at).locale("id").format("D MMM YYYY") },
    {
      title: "Tayang",
      key: "published",
      width: 90,
      render: (_, post) => <Switch size="small" checked={post.is_published} onChange={(value) => update(post, { is_published: value })} />,
    },
    {
      title: "",
      key: "more",
      width: 56,
      fixed: "right",
      render: (_, post) => (
        <Dropdown
          trigger={["click"]}
          menu={{
            items: [
              { key: "edit", label: "Ubah" },
              { key: "pin", label: post.is_pinned ? "Lepas sematan" : "Sematkan di atas" },
              { key: "blast", icon: <SendOutlined />, label: "Blast ke peserta", disabled: !post.is_published },
              { type: "divider" },
              { key: "delete", label: "Hapus", danger: true },
            ],
            onClick: ({ key }) => {
              if (key === "edit") open(post);
              if (key === "pin") update(post, { is_pinned: !post.is_pinned });
              if (key === "blast") navigate("/blast", { state: { blastDraft: blastDraftFor(post) } });
              if (key === "delete") remove(post);
            },
          }}
        >
          <Button type="text" icon={<MoreOutlined />} aria-label={`Aksi untuk ${post.title}`} />
        </Dropdown>
      ),
    },
  ];

  return (
    <div className="tl-page">
      <PageHeader
        title="Informasi"
        subtitle="Dokumen untuk halaman Informasi di web, misalnya formasi CPNS dan informasi umum di Google Drive."
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => open("new")}>
            Tambah Informasi
          </Button>
        }
      />
      <Card className="tl-card" bodyStyle={{ padding: 0 }}>
        <Table
          rowKey="information_id"
          columns={columns}
          dataSource={items}
          loading={loading}
          scroll={{ x: "max-content" }}
          pagination={{ pageSize: 20, hideOnSinglePage: true }}
          locale={{ emptyText: "Belum ada informasi. Klik Tambah Informasi untuk menambahkan dokumen pertama." }}
        />
      </Card>

      <Modal
        title={editing === "new" ? "Tambah informasi" : "Ubah informasi"}
        open={Boolean(editing)}
        onCancel={() => setEditing(undefined)}
        onOk={save}
        okText="Simpan"
        cancelText="Batal"
        confirmLoading={saving}
        destroyOnClose
        width={640}
      >
        <Form form={form} layout="vertical" requiredMark="optional">
          <Form.Item name="title" label="Judul" rules={[{ required: true, whitespace: true, message: "Judul wajib diisi" }, { max: 150 }]}>
            <Input placeholder="Contoh: Rincian Formasi CPNS 2026" />
          </Form.Item>
          <Form.Item
            name="slug"
            label="Alamat halaman"
            extra={
              editing === "new"
                ? "Boleh dikosongkan: dibuat otomatis dari judul, mis. rincian-formasi-cpns-2026."
                : "Hati-hati mengubahnya: link yang sudah dibagikan atau di-blast akan tidak berlaku."
            }
            rules={[
              { max: 80, message: "Maksimal 80 karakter" },
              { pattern: /^[a-z0-9]+(-[a-z0-9]+)*$/, message: "Hanya huruf kecil, angka, dan tanda hubung (-)" },
            ]}
          >
            <Input addonBefore="/informasi/" placeholder="otomatis dari judul" />
          </Form.Item>
          <Form.Item name="link_url" label="Link dokumen" extra="Link Google Drive (file, folder, Docs, atau Sheets). Pastikan aksesnya “Siapa saja yang memiliki link”." rules={[{ required: true, message: "Link wajib diisi" }, { type: "url", message: "Masukkan alamat lengkap, diawali https://" }]}>
            <Input placeholder="https://drive.google.com/..." />
          </Form.Item>
          <Form.Item name="category" label="Kategori" extra="Pilih atau ketik kategori baru. Peserta bisa menyaring berdasarkan kategori." rules={[{ max: 60 }]}>
            <AutoComplete options={categoryOptions} filterOption={(input, option) => String(option?.value).toLowerCase().includes(input.toLowerCase())} placeholder="Formasi" />
          </Form.Item>
          <Form.Item name="description" label="Keterangan" rules={[{ max: 3000 }]}>
            <Input.TextArea rows={4} maxLength={3000} showCount placeholder="Ringkasan isi dokumen atau hal yang perlu diperhatikan peserta." />
          </Form.Item>
          <Space size={24} wrap align="start">
            <Form.Item name="link_label" label="Teks tombol" extra="Kosong = “Buka di Google Drive”." rules={[{ max: 60 }]}>
              <Input placeholder="Unduh formasi" style={{ width: 220 }} />
            </Form.Item>
            <Form.Item name="published_at" label="Tanggal" rules={[{ required: true, message: "Tanggal wajib diisi" }]}>
              <DatePicker format="D MMM YYYY" allowClear={false} />
            </Form.Item>
          </Space>
          <Space size={32} wrap>
            <Form.Item name="is_published" label="Tayang di web" valuePropName="checked">
              <Switch />
            </Form.Item>
            <Form.Item name="is_pinned" label="Sematkan di atas" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  );
};

export default InformationScreen;
