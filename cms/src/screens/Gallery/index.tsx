import { useEffect, useState } from "react";
import { Button, Card, Dropdown, Form, Image, Input, InputNumber, Modal, Space, Switch, Table, Typography, message } from "antd";
import type { TableProps } from "antd";
import { MoreOutlined, PictureOutlined, PlusOutlined } from "@ant-design/icons";
import PageHeader from "../../components/kit/PageHeader";
import ImagePicker from "../../components/ImagePicker";
import {
  apiCreateGallery,
  apiDeleteGallery,
  apiGetGallery,
  apiUpdateGallery,
  apiUploadGalleryImage,
  type GalleryInput,
  type GalleryItem,
} from "../../api/landing";
import { getErrorMessage } from "../../helpers/errorHandler";

const { Text } = Typography;

/** Photos for the landing page's Galeri and the hero collage. */
const GalleryScreen = () => {
  const [form] = Form.useForm<GalleryInput>();
  const [items, setItems] = useState<GalleryItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<GalleryItem | "new">();
  const [file, setFile] = useState<File>();
  const [saving, setSaving] = useState(false);

  const load = () => {
    setLoading(true);
    apiGetGallery()
      .then(setItems)
      .catch((err) => message.error(getErrorMessage(err)))
      .finally(() => setLoading(false));
  };
  useEffect(load, []);

  const open = (item: GalleryItem | "new") => {
    setEditing(item);
    setFile(undefined);
    const current = item === "new" ? undefined : item;
    const nextOrder = items.reduce((max, row) => Math.max(max, row.sort_order), 0) + 10;
    form.setFieldsValue({ title: current?.title || "", sort_order: current?.sort_order ?? nextOrder, is_published: current?.is_published ?? true });
  };

  const save = async () => {
    const values = await form.validateFields();
    if (editing === "new" && !file) {
      message.error("Pilih foto kegiatan terlebih dahulu");
      return;
    }
    setSaving(true);
    try {
      const saved = editing === "new" ? await apiCreateGallery(values) : await apiUpdateGallery(editing!.gallery_id, values);
      if (file) await apiUploadGalleryImage(saved.gallery_id, file);
      message.success(editing === "new" ? "Foto ditambahkan ke galeri" : "Galeri diperbarui");
      setEditing(undefined);
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
      load();
    } finally {
      setSaving(false);
    }
  };

  const togglePublish = async (item: GalleryItem, value: boolean) => {
    try {
      await apiUpdateGallery(item.gallery_id, { title: item.title, sort_order: item.sort_order, is_published: value });
      setItems((list) => list.map((row) => (row.gallery_id === item.gallery_id ? { ...row, is_published: value } : row)));
    } catch (err) {
      message.error(getErrorMessage(err));
    }
  };

  const remove = (item: GalleryItem) =>
    Modal.confirm({
      title: "Hapus foto ini?",
      content: `"${item.title}" akan hilang dari galeri landing page.`,
      okText: "Hapus",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: async () => {
        await apiDeleteGallery(item.gallery_id);
        message.success("Foto dihapus");
        load();
      },
    });

  const columns: TableProps<GalleryItem>["columns"] = [
    { title: "#", dataIndex: "sort_order", key: "sort_order", width: 70 },
    {
      title: "Foto",
      key: "image",
      width: 150,
      render: (_, item) =>
        item.image_url ? (
          <Image src={item.image_url} width={120} height={80} style={{ objectFit: "cover", borderRadius: 8 }} />
        ) : (
          <Text type="warning">
            <PictureOutlined /> Belum ada foto
          </Text>
        ),
    },
    { title: "Judul kegiatan", dataIndex: "title", key: "title", width: 420 },
    {
      title: "Tayang",
      key: "published",
      width: 90,
      render: (_, item) => <Switch size="small" checked={item.is_published} onChange={(value) => togglePublish(item, value)} />,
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
              { key: "edit", label: "Ubah / ganti foto" },
              { key: "delete", label: "Hapus", danger: true },
            ],
            onClick: ({ key }) => (key === "delete" ? remove(item) : open(item)),
          }}
        >
          <Button type="text" icon={<MoreOutlined />} aria-label={`Aksi untuk ${item.title}`} />
        </Dropdown>
      ),
    },
  ];

  return (
    <div className="tl-page">
      <PageHeader
        title="Galeri"
        subtitle={`${items.length} foto · tampil di bagian Galeri dan kolase Hero landing page, berurutan dari angka terkecil`}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => open("new")}>
            Tambah Foto
          </Button>
        }
      />
      <Card className="tl-card" bodyStyle={{ padding: 0 }}>
        <Table
          rowKey="gallery_id"
          columns={columns}
          dataSource={items}
          loading={loading}
          scroll={{ x: "max-content" }}
          pagination={{ pageSize: 20, hideOnSinglePage: true }}
        />
      </Card>

      <Modal
        title={editing === "new" ? "Tambah foto galeri" : "Ubah foto galeri"}
        open={Boolean(editing)}
        onCancel={() => setEditing(undefined)}
        onOk={save}
        okText="Simpan"
        cancelText="Batal"
        confirmLoading={saving}
        destroyOnClose
        width={600}
      >
        <Form form={form} layout="vertical" requiredMark="optional">
          <Form.Item label="Foto" required extra="Foto mendatar (landscape) paling pas. Foto pertama tampil paling besar.">
            <ImagePicker current={editing && editing !== "new" ? editing.image_url : undefined} value={file} onChange={setFile} />
          </Form.Item>
          <Form.Item name="title" label="Judul kegiatan" rules={[{ required: true, whitespace: true, message: "Judul wajib diisi" }, { max: 150 }]}>
            <Input placeholder="Contoh: Tryout UTBK bersama GenZakat Dompet Dhuafa" />
          </Form.Item>
          <Space size={32} wrap>
            <Form.Item name="sort_order" label="Urutan" extra="Angka kecil tampil lebih dulu.">
              <InputNumber min={0} max={100000} />
            </Form.Item>
            <Form.Item name="is_published" label="Tayang di landing page" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  );
};

export default GalleryScreen;
