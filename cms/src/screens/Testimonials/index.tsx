import { useEffect, useRef, useState } from "react";
import {
  Alert,
  Avatar,
  Button,
  Card,
  Dropdown,
  Form,
  Input,
  InputNumber,
  Modal,
  Segmented,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Typography,
  message,
} from "antd";
import type { TableProps } from "antd";
import { CheckOutlined, ClockCircleOutlined, CloseOutlined, LinkOutlined, MoreOutlined, PlusOutlined, UserOutlined } from "@ant-design/icons";
import PageHeader from "../../components/kit/PageHeader";
import UserName from "../../components/kit/UserName";
import {
  apiCreateTestimonial,
  apiDeleteTestimonial,
  apiGetTestimonials,
  apiSearchParticipants,
  apiUpdateTestimonial,
  type Testimonial,
  type TestimonialInput,
} from "../../api/testimonial";
import { getErrorMessage } from "../../helpers/errorHandler";

const { Text, Paragraph } = Typography;
type AccountOption = { value: string; label: string; name: string; detail: string };

/** Landing-page testimonials: order, publish, and link to participant accounts. */
const TestimonialsScreen = () => {
  const [items, setItems] = useState<Testimonial[]>([]);
  const [filter, setFilter] = useState<"all" | "pending">("all");
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<Testimonial | "new">();
  const [saving, setSaving] = useState(false);
  const [accounts, setAccounts] = useState<AccountOption[]>([]);
  const [searching, setSearching] = useState(false);
  const searchTimer = useRef<number>();
  const [form] = Form.useForm<TestimonialInput>();

  const load = () =>
    apiGetTestimonials()
      .then(setItems)
      .catch((err) => message.error(getErrorMessage(err)))
      .finally(() => setLoading(false));

  useEffect(() => {
    load();
  }, []);

  const searchAccounts = (text: string) => {
    window.clearTimeout(searchTimer.current);
    if (!text.trim()) return;
    searchTimer.current = window.setTimeout(async () => {
      setSearching(true);
      try {
        const users = await apiSearchParticipants(text.trim());
        setAccounts(
          users.slice(0, 20).map((user) => ({
            value: user.user_id,
            label: `${user.name} · @${user.username} (${user.email})`,
            name: user.name,
            detail: user.email,
          })),
        );
      } catch {
        setAccounts([]);
      } finally {
        setSearching(false);
      }
    }, 300);
  };

  const open = (item: Testimonial | "new") => {
    setEditing(item);
    const current = item === "new" ? undefined : item;
    form.setFieldsValue({
      name: current?.name || "",
      subtext: current?.subtext || "",
      message: current?.message || "",
      photo_url: current?.photo_url || "",
      user_id: current?.user_id || "",
      sort_order: current?.sort_order ?? (items.length + 1) * 10,
      is_published: current?.is_published ?? true,
    });
    setAccounts(
      current?.account
        ? [
            {
              value: current.account.user_id,
              label: `${current.account.name} · @${current.account.username}${current.account.email ? ` (${current.account.email})` : ""}`,
              name: current.account.name,
              detail: current.account.email || "",
            },
          ]
        : [],
    );
    // Suggest accounts with the same name; the admin confirms the right person.
    if (current && !current.account) searchAccounts(current.name);
  };

  const save = async () => {
    const values = await form.validateFields();
    setSaving(true);
    try {
      const data = { ...values, user_id: values.user_id || "" };
      if (editing === "new") await apiCreateTestimonial(data);
      else if (editing) await apiUpdateTestimonial(editing.testimonial_id, data);
      message.success("Testimoni disimpan");
      setEditing(undefined);
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const togglePublish = async (item: Testimonial, published: boolean) => {
    try {
      await apiUpdateTestimonial(item.testimonial_id, {
        name: item.name,
        subtext: item.subtext,
        message: item.message,
        photo_url: item.photo_url,
        user_id: item.user_id || "",
        sort_order: item.sort_order,
        is_published: published,
      });
      setItems((list) =>
        list.map((row) =>
          row.testimonial_id === item.testimonial_id ? { ...row, is_published: published, status: published ? "published" : "hidden" } : row
        )
      );
      if (item.status === "pending") {
        message.success(published ? `Testimoni ${item.name} disetujui dan tampil di landing page` : `Testimoni ${item.name} ditolak`);
      }
    } catch (err) {
      message.error(getErrorMessage(err));
    }
  };

  const remove = (item: Testimonial) =>
    Modal.confirm({
      title: "Hapus testimoni?",
      content: `Testimoni dari ${item.name} akan hilang dari landing page.`,
      okText: "Hapus",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: async () => {
        await apiDeleteTestimonial(item.testimonial_id);
        message.success("Testimoni dihapus");
        load();
      },
    });

  const linked = items.filter((item) => item.account).length;
  const pending = items.filter((item) => item.status === "pending").length;
  const visibleItems = filter === "pending" ? items.filter((item) => item.status === "pending") : items;

  const reject = (item: Testimonial) =>
    Modal.confirm({
      title: "Tolak testimoni ini?",
      content: `Testimoni dari ${item.name} tidak akan tampil. Peserta mendapat notifikasi dan bisa mengedit lalu mengirim ulang.`,
      okText: "Tolak",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: () => togglePublish(item, false),
    });

  const columns: TableProps<Testimonial>["columns"] = [
    { title: "#", dataIndex: "sort_order", key: "sort_order", width: 70 },
    {
      title: "Pemberi testimoni",
      key: "name",
      width: 290,
      render: (_, item) => (
        <Space size={12}>
          <Avatar size={44} src={item.display_photo_url || undefined} icon={<UserOutlined />} />
          <div style={{ minWidth: 0, maxWidth: 210 }}>
            <UserName name={item.name} badges={item.badges} showPackage={false} />
            <Text type="secondary" style={{ display: "block", fontSize: 12 }} ellipsis>
              {item.subtext || "-"}
            </Text>
            {item.submitted_by_user && (
              <Tag color="purple" style={{ marginTop: 4, marginInlineEnd: 0 }}>
                Ditulis peserta
              </Tag>
            )}
          </div>
        </Space>
      ),
    },
    {
      title: "Akun",
      key: "account",
      width: 170,
      render: (_, item) =>
        item.account ? (
          <Tag icon={<LinkOutlined />} color="blue" style={{ margin: 0 }}>
            @{item.account.username}
          </Tag>
        ) : (
          <Text type="secondary">Belum terhubung</Text>
        ),
    },
    {
      title: "Testimoni",
      key: "message",
      width: 300,
      render: (_, item) => (
        <Paragraph style={{ margin: 0 }} ellipsis={{ rows: 2, tooltip: item.message }}>
          {item.message}
        </Paragraph>
      ),
    },
    {
      title: "Status",
      key: "status",
      width: 200,
      render: (_, item) =>
        item.status === "pending" ? (
          <Space direction="vertical" size={6}>
            <Tag icon={<ClockCircleOutlined />} color="gold" style={{ margin: 0 }}>
              Menunggu persetujuan
            </Tag>
            <Space size={6}>
              <Button size="small" type="primary" icon={<CheckOutlined />} onClick={() => togglePublish(item, true)}>
                Setujui
              </Button>
              <Button size="small" danger icon={<CloseOutlined />} onClick={() => reject(item)}>
                Tolak
              </Button>
            </Space>
          </Space>
        ) : (
          <Space size={8}>
            <Switch size="small" checked={item.is_published} onChange={(value) => togglePublish(item, value)} />
            <Text type="secondary" style={{ fontSize: 12 }}>
              {item.is_published ? "Tayang" : "Disembunyikan"}
            </Text>
          </Space>
        ),
    },
    {
      title: "",
      key: "more",
      width: 56,
      fixed: "right",
      render: (_, item) => (
        <Dropdown
          trigger={["click"]}
          menu={{
            items: [
              { key: "edit", label: "Ubah / hubungkan akun" },
              { key: "delete", label: "Hapus", danger: true },
            ],
            onClick: ({ key }) => (key === "delete" ? remove(item) : open(item)),
          }}
        >
          <Button type="text" icon={<MoreOutlined />} aria-label={`Aksi untuk ${item.name}`} />
        </Dropdown>
      ),
    },
  ];

  return (
    <div className="tl-page">
      <PageHeader
        title="Testimoni"
        subtitle={`${items.length} testimoni · ${linked} terhubung ke akun peserta`}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => open("new")}>
            Tambah Testimoni
          </Button>
        }
      />
      {pending > 0 && filter === "all" && (
        <Alert
          type="warning"
          showIcon
          icon={<ClockCircleOutlined />}
          message={`${pending} testimoni dari peserta menunggu persetujuan`}
          description="Testimoni peserta baru tampil di landing page setelah disetujui. Periksa isinya dulu, lalu pilih Setujui atau Tolak."
          action={
            <Button type="primary" onClick={() => setFilter("pending")}>
              Tinjau
            </Button>
          }
        />
      )}
      {items.length > 0 && pending === 0 && linked < items.length && (
        <Alert
          type="info"
          showIcon
          message="Hubungkan testimoni ke akun peserta"
          description="Testimoni yang terhubung menampilkan centang biru dan lencana pemiliknya, dan memakai foto akun bila foto testimoni kosong. Buka menu ⋮ lalu pilih akun yang benar; daftar akun dengan nama yang mirip muncul otomatis."
        />
      )}
      <Segmented
        style={{ alignSelf: "flex-start" }}
        value={filter}
        onChange={(value) => setFilter(value as "all" | "pending")}
        options={[
          { label: `Semua (${items.length})`, value: "all" },
          { label: `Menunggu persetujuan (${pending})`, value: "pending" },
        ]}
      />
      <Card className="tl-card" bodyStyle={{ padding: 0 }}>
        <Table
          rowKey="testimonial_id"
          columns={columns}
          dataSource={visibleItems}
          locale={{ emptyText: filter === "pending" ? "Tidak ada testimoni yang menunggu persetujuan" : undefined }}
          loading={loading}
          scroll={{ x: "max-content" }}
          pagination={{ pageSize: 20, hideOnSinglePage: true }}
        />
      </Card>

      <Modal
        title={editing === "new" ? "Tambah testimoni" : "Ubah testimoni"}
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
          <Form.Item name="user_id" label="Akun peserta" extra="Opsional. Ketik nama, email, atau username untuk mencari akun.">
            <Select
              allowClear
              showSearch
              filterOption={false}
              onSearch={searchAccounts}
              loading={searching}
              placeholder="Belum terhubung ke akun"
              notFoundContent={searching ? "Mencari..." : "Tidak ada akun yang cocok"}
              options={accounts.map((account) => ({ value: account.value, label: account.label }))}
            />
          </Form.Item>
          <Form.Item name="name" label="Nama ditampilkan" rules={[{ required: true, message: "Nama wajib diisi" }, { max: 100 }]}>
            <Input />
          </Form.Item>
          <Form.Item name="subtext" label="Keterangan" rules={[{ max: 150 }]}>
            <Input placeholder="Contoh: Lolos CPNS 2026, Kementerian Keuangan" />
          </Form.Item>
          <Form.Item name="message" label="Testimoni" rules={[{ required: true, message: "Isi testimoni wajib diisi" }, { max: 1000 }]}>
            <Input.TextArea rows={5} maxLength={1000} showCount />
          </Form.Item>
          <Form.Item name="photo_url" label="Foto" extra="Alamat https:// foto. Kosongkan untuk memakai foto profil akun yang terhubung.">
            <Input />
          </Form.Item>
          <Space size={24}>
            <Form.Item name="sort_order" label="Urutan" extra="Angka kecil tampil lebih dulu.">
              <InputNumber min={0} max={100000} />
            </Form.Item>
            <Form.Item
              name="is_published"
              label="Tayang di landing page"
              valuePropName="checked"
              extra={editing && editing !== "new" && editing.status === "pending" ? "Testimoni peserta: aktif = disetujui, nonaktif = ditolak." : undefined}
            >
              <Switch />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  );
};

export default TestimonialsScreen;
