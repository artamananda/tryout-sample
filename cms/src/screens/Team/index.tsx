import { useEffect, useState } from "react";
import { Avatar, Button, Card, Dropdown, Form, Input, InputNumber, Modal, Space, Switch, Table, Typography, message } from "antd";
import type { TableProps } from "antd";
import { MoreOutlined, PlusOutlined, UserOutlined } from "@ant-design/icons";
import PageHeader from "../../components/kit/PageHeader";
import ImagePicker from "../../components/ImagePicker";
import {
  apiCreateMember,
  apiDeleteMember,
  apiGetTeam,
  apiUpdateMember,
  apiUploadMemberPhoto,
  type TeamInput,
  type TeamMember,
} from "../../api/landing";
import { getErrorMessage } from "../../helpers/errorHandler";

const { Text } = Typography;

/** People shown in the landing page's "TIM Telisik". */
const TeamScreen = () => {
  const [form] = Form.useForm<TeamInput>();
  const [members, setMembers] = useState<TeamMember[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState<TeamMember | "new">();
  const [file, setFile] = useState<File>();
  const [saving, setSaving] = useState(false);

  const load = () => {
    setLoading(true);
    apiGetTeam()
      .then(setMembers)
      .catch((err) => message.error(getErrorMessage(err)))
      .finally(() => setLoading(false));
  };
  useEffect(load, []);

  const open = (member: TeamMember | "new") => {
    setEditing(member);
    setFile(undefined);
    const current = member === "new" ? undefined : member;
    const nextOrder = members.reduce((max, row) => Math.max(max, row.sort_order), 0) + 10;
    form.setFieldsValue({
      name: current?.name || "",
      job: current?.job || "",
      university: current?.university || "",
      sort_order: current?.sort_order ?? nextOrder,
      is_published: current?.is_published ?? true,
    });
  };

  const toInput = (member: TeamMember, changes: Partial<TeamInput> = {}): TeamInput => ({
    name: member.name,
    job: member.job,
    university: member.university,
    sort_order: member.sort_order,
    is_published: member.is_published,
    ...changes,
  });

  const save = async () => {
    const values = await form.validateFields();
    setSaving(true);
    try {
      const saved = editing === "new" ? await apiCreateMember(values) : await apiUpdateMember(editing!.member_id, values);
      if (file) await apiUploadMemberPhoto(saved.member_id, file);
      message.success(editing === "new" ? "Anggota tim ditambahkan" : "Data anggota tim diperbarui");
      setEditing(undefined);
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
      load();
    } finally {
      setSaving(false);
    }
  };

  const togglePublish = async (member: TeamMember, value: boolean) => {
    try {
      await apiUpdateMember(member.member_id, toInput(member, { is_published: value }));
      setMembers((list) => list.map((row) => (row.member_id === member.member_id ? { ...row, is_published: value } : row)));
    } catch (err) {
      message.error(getErrorMessage(err));
    }
  };

  const remove = (member: TeamMember) =>
    Modal.confirm({
      title: "Hapus anggota tim?",
      content: `${member.name} akan hilang dari bagian TIM Telisik di landing page.`,
      okText: "Hapus",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: async () => {
        await apiDeleteMember(member.member_id);
        message.success("Anggota tim dihapus");
        load();
      },
    });

  const columns: TableProps<TeamMember>["columns"] = [
    { title: "#", dataIndex: "sort_order", key: "sort_order", width: 70 },
    {
      title: "Anggota",
      key: "name",
      width: 340,
      render: (_, member) => (
        <Space size={12}>
          <Avatar shape="square" size={52} src={member.photo_url || undefined} icon={<UserOutlined />} style={{ borderRadius: 10 }} />
          <div>
            <div style={{ fontWeight: 600 }}>{member.name}</div>
            <Text type="secondary" style={{ fontSize: 12 }}>
              {member.job || "-"}
            </Text>
          </div>
        </Space>
      ),
    },
    { title: "Kampus / instansi", dataIndex: "university", key: "university", width: 240 },
    {
      title: "Tayang",
      key: "published",
      width: 90,
      render: (_, member) => <Switch size="small" checked={member.is_published} onChange={(value) => togglePublish(member, value)} />,
    },
    {
      title: "",
      key: "more",
      width: 56,
      fixed: "right",
      render: (_, member) => (
        <Dropdown
          trigger={["click"]}
          menu={{
            items: [
              { key: "edit", label: "Ubah / ganti foto" },
              { key: "delete", label: "Hapus", danger: true },
            ],
            onClick: ({ key }) => (key === "delete" ? remove(member) : open(member)),
          }}
        >
          <Button type="text" icon={<MoreOutlined />} aria-label={`Aksi untuk ${member.name}`} />
        </Dropdown>
      ),
    },
  ];

  return (
    <div className="tl-page">
      <PageHeader
        title="Tim Telisik"
        subtitle={`${members.length} anggota · tampil di bagian TIM Telisik landing page, berurutan dari angka terkecil`}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => open("new")}>
            Tambah Anggota
          </Button>
        }
      />
      <Card className="tl-card" bodyStyle={{ padding: 0 }}>
        <Table
          rowKey="member_id"
          columns={columns}
          dataSource={members}
          loading={loading}
          scroll={{ x: "max-content" }}
          pagination={{ pageSize: 30, hideOnSinglePage: true }}
        />
      </Card>

      <Modal
        title={editing === "new" ? "Tambah anggota tim" : "Ubah anggota tim"}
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
          <Form.Item label="Foto" extra="Foto persegi paling pas. Tanpa foto, tampil foto default.">
            <ImagePicker shape="square" current={editing && editing !== "new" ? editing.photo_url : undefined} value={file} onChange={setFile} />
          </Form.Item>
          <Form.Item name="name" label="Nama" rules={[{ required: true, whitespace: true, message: "Nama wajib diisi" }, { max: 100 }]}>
            <Input />
          </Form.Item>
          <Form.Item name="job" label="Peran" rules={[{ max: 100 }]}>
            <Input placeholder="Contoh: Mentor, Koordinator Harian" />
          </Form.Item>
          <Form.Item name="university" label="Kampus / instansi" rules={[{ max: 150 }]}>
            <Input placeholder="Contoh: Universitas Sriwijaya" />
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

export default TeamScreen;
