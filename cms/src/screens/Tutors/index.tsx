import { useEffect, useRef, useState } from "react";
import { Alert, Avatar, Button, Card, Dropdown, Form, Input, Modal, Radio, Segmented, Select, Space, Table, Tag, Typography, message } from "antd";
import type { TableProps } from "antd";
import { MoreOutlined, PlusOutlined, UserOutlined } from "@ant-design/icons";
import PageHeader from "../../components/kit/PageHeader";
import UserName from "../../components/kit/UserName";
import { VERIFIED_LABELS } from "../../types/badge.type";
import { apiRemoveVerification, apiSetVerification } from "../../api/user";
import { apiGetPrograms } from "../../api/programOps";
import { apiSearchParticipants } from "../../api/testimonial";
import { apiCreateTutor, apiGetTutors, apiPromoteTutor, apiResetTutorPassword, apiRevokeTutor, apiSetTutorPrograms, type Tutor } from "../../api/tutor";
import { PasswordInput, showLoginDetails } from "../../components/PasswordGenerator";
import { generatePassword } from "../../helpers/password";
import { getErrorMessage } from "../../helpers/errorHandler";

const { Text } = Typography;

type Mode = "new" | "promote";
type FormValues = { name: string; username: string; email: string; password: string; user_id?: string; program_ids: string[] };

/** Tutor accounts and the programs they teach. Tutors log in on the web. */
const TutorsScreen = () => {
  const [form] = Form.useForm<FormValues>();
  const [tutors, setTutors] = useState<Tutor[]>([]);
  const [programs, setPrograms] = useState<{ value: string; label: string }[]>([]);
  const [loading, setLoading] = useState(true);
  const [adding, setAdding] = useState(false);
  const [mode, setMode] = useState<Mode>("new");
  const [editing, setEditing] = useState<Tutor>();
  const [editPrograms, setEditPrograms] = useState<string[]>([]);
  const [resetting, setResetting] = useState<Tutor>();
  const [newPassword, setNewPassword] = useState("");
  const [verifying, setVerifying] = useState<Tutor>();
  const [verifyLabel, setVerifyLabel] = useState("tutor");
  const [saving, setSaving] = useState(false);
  const [accounts, setAccounts] = useState<{ value: string; label: string }[]>([]);
  const [searching, setSearching] = useState(false);
  const searchTimer = useRef<ReturnType<typeof setTimeout>>();

  const load = () => {
    setLoading(true);
    apiGetTutors()
      .then(setTutors)
      .catch((err) => message.error(getErrorMessage(err)))
      .finally(() => setLoading(false));
  };
  useEffect(() => {
    load();
    apiGetPrograms()
      .then((list) => setPrograms(list.map((p) => ({ value: p.program_id, label: p.name }))))
      .catch(() => undefined);
  }, []);

  const searchAccounts = (text: string) => {
    clearTimeout(searchTimer.current);
    if (text.trim().length < 2) return;
    searchTimer.current = setTimeout(async () => {
      setSearching(true);
      try {
        const users = await apiSearchParticipants(text.trim());
        setAccounts(users.map((u) => ({ value: u.user_id, label: `${u.name} · @${u.username} (${u.email})` })));
      } finally {
        setSearching(false);
      }
    }, 300);
  };

  const openAdd = () => {
    form.resetFields();
    form.setFieldsValue({ password: generatePassword() });
    setMode("new");
    setAccounts([]);
    setAdding(true);
  };

  const save = async () => {
    const values = await form.validateFields();
    setSaving(true);
    try {
      if (mode === "new") {
        await apiCreateTutor({ name: values.name, username: values.username, email: values.email, password: values.password, program_ids: values.program_ids || [] });
        showLoginDetails({ title: "Akun tutor dibuat", name: values.name, email: values.email.trim().toLowerCase(), password: values.password });
      } else {
        await apiPromoteTutor(values.user_id!, values.program_ids || []);
        message.success("Akun dijadikan tutor. Minta tutor login ulang di web TELISIK.");
      }
      setAdding(false);
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const savePrograms = async () => {
    if (!editing) return;
    setSaving(true);
    try {
      await apiSetTutorPrograms(editing.user_id, editPrograms);
      message.success("Program tutor diperbarui");
      setEditing(undefined);
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const resetPassword = async () => {
    if (!resetting) return;
    if (newPassword.trim().length < 8) {
      message.error("Password minimal 8 karakter");
      return;
    }
    setSaving(true);
    try {
      await apiResetTutorPassword(resetting.user_id, newPassword);
      showLoginDetails({ title: "Password tutor diganti", name: resetting.name, email: resetting.email, password: newPassword });
      setResetting(undefined);
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const saveVerification = async () => {
    if (!verifying) return;
    setSaving(true);
    try {
      await apiSetVerification(verifying.user_id, verifyLabel);
      message.success(`${verifying.name} sekarang terverifikasi.`);
      setVerifying(undefined);
      load();
    } catch (err) {
      message.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const removeVerification = (tutor: Tutor) =>
    Modal.confirm({
      title: "Cabut centang biru?",
      content: `${tutor.name} tidak lagi tampil sebagai ${tutor.badges?.verified?.label_name || "terverifikasi"}.`,
      okText: "Cabut",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: async () => {
        try {
          await apiRemoveVerification(tutor.user_id);
          message.success(`Centang biru ${tutor.name} dicabut.`);
          load();
        } catch (err) {
          message.error(getErrorMessage(err));
        }
      },
    });

  const revoke = (tutor: Tutor) =>
    Modal.confirm({
      title: "Cabut akses tutor?",
      content: `${tutor.name} kembali menjadi akun peserta biasa dan tidak bisa lagi membuka pembahasan program.`,
      okText: "Cabut akses",
      okButtonProps: { danger: true },
      cancelText: "Batal",
      onOk: async () => {
        await apiRevokeTutor(tutor.user_id);
        message.success("Akses tutor dicabut");
        load();
      },
    });

  const columns: TableProps<Tutor>["columns"] = [
    {
      title: "Tutor",
      key: "name",
      width: 320,
      render: (_, t) => (
        <Space size={12}>
          <Avatar src={t.picture_url || undefined} icon={<UserOutlined />} />
          <div>
            <UserName name={t.name} badges={t.badges} showPackage={false} />
            <Text type="secondary" style={{ fontSize: 12, display: "block" }}>
              @{t.username} · {t.email}
            </Text>
          </div>
        </Space>
      ),
    },
    {
      title: "Program",
      key: "programs",
      render: (_, t) =>
        t.programs.length ? (
          <Space size={[4, 4]} wrap>
            {t.programs.map((p) => (
              <Tag key={p.program_id} color="blue" style={{ margin: 0 }}>
                {p.name}
              </Tag>
            ))}
          </Space>
        ) : (
          <Text type="warning">Belum ada program</Text>
        ),
    },
    {
      title: "",
      key: "more",
      width: 56,
      fixed: "right",
      render: (_, t) => (
        <Dropdown
          trigger={["click"]}
          menu={{
            items: [
              { key: "programs", label: "Atur program" },
              { key: "verify", label: t.badges?.verified ? "Ubah centang biru" : "Beri centang biru" },
              ...(t.badges?.verified ? [{ key: "unverify", label: "Cabut centang biru" }] : []),
              { key: "password", label: "Reset password" },
              { key: "revoke", label: "Cabut akses tutor", danger: true },
            ],
            onClick: ({ key }) => {
              if (key === "verify") {
                setVerifyLabel(t.badges?.verified?.label || "tutor");
                setVerifying(t);
              } else if (key === "unverify") {
                removeVerification(t);
              } else if (key === "password") {
                setResetting(t);
                setNewPassword(generatePassword());
              } else if (key === "programs") {
                setEditing(t);
                setEditPrograms(t.programs.map((p) => p.program_id));
              } else revoke(t);
            },
          }}
        >
          <Button type="text" icon={<MoreOutlined />} aria-label={`Aksi untuk ${t.name}`} />
        </Dropdown>
      ),
    },
  ];

  const programSelect = (
    <Select mode="multiple" allowClear showSearch optionFilterProp="label" placeholder="Pilih program yang dipegang" options={programs} />
  );

  return (
    <div className="tl-page">
      <PageHeader
        title="Tutor"
        subtitle="Tutor login di web TELISIK dan bisa membuka pembahasan semua tryout pada program yang ia pegang, kapan saja."
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={openAdd}>
            Tambah Tutor
          </Button>
        }
      />
      <Card className="tl-card" bodyStyle={{ padding: 0 }}>
        <Table
          rowKey="user_id"
          columns={columns}
          dataSource={tutors}
          loading={loading}
          scroll={{ x: "max-content" }}
          pagination={{ pageSize: 20, hideOnSinglePage: true }}
          locale={{ emptyText: "Belum ada tutor. Klik Tambah Tutor." }}
        />
      </Card>

      <Modal title="Tambah tutor" open={adding} onCancel={() => setAdding(false)} onOk={save} okText="Simpan" cancelText="Batal" confirmLoading={saving} destroyOnClose width={600}>
        <Segmented
          block
          value={mode}
          onChange={(v) => setMode(v as Mode)}
          options={[
            { label: "Buat akun baru", value: "new" },
            { label: "Dari akun yang sudah ada", value: "promote" },
          ]}
          style={{ marginBottom: 16 }}
        />
        <Form form={form} layout="vertical" requiredMark="optional">
          {mode === "new" ? (
            <>
              <Form.Item name="name" label="Nama" rules={[{ required: true, whitespace: true, message: "Nama wajib diisi" }, { max: 100 }]}>
                <Input />
              </Form.Item>
              <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))", columnGap: 16 }}>
                <Form.Item name="username" label="Username" rules={[{ required: true, message: "Username wajib diisi" }, { min: 3, max: 50 }]}>
                  <Input placeholder="mis. tutor.rina" />
                </Form.Item>
                <Form.Item name="email" label="Email" rules={[{ required: true, type: "email", message: "Email tidak valid" }]}>
                  <Input />
                </Form.Item>
              </div>
              <Form.Item name="password" label="Password awal" extra="Minimal 8 karakter. Tutor bisa menggantinya sendiri di Profil Saya." rules={[{ required: true, message: "Password wajib diisi" }, { min: 8, message: "Minimal 8 karakter" }]}>
                <PasswordInput />
              </Form.Item>
            </>
          ) : (
            <>
              <Alert type="info" showIcon style={{ marginBottom: 16 }} message="Akun peserta ini berubah menjadi tutor: menu peserta diganti menu tutor, dan ia tidak lagi mengerjakan tryout dengan akun ini." />
              <Form.Item name="user_id" label="Akun" rules={[{ required: true, message: "Pilih akun" }]} extra="Ketik nama, email, atau username.">
                <Select showSearch filterOption={false} onSearch={searchAccounts} loading={searching} placeholder="Cari akun peserta" options={accounts} notFoundContent={searching ? "Mencari..." : "Ketik minimal 2 huruf"} />
              </Form.Item>
            </>
          )}
          <Form.Item name="program_ids" label="Program yang dipegang" extra="Bisa diubah kapan saja.">
            {programSelect}
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="Centang biru"
        open={Boolean(verifying)}
        okText="Simpan"
        cancelText="Batal"
        confirmLoading={saving}
        onOk={saveVerification}
        onCancel={() => setVerifying(undefined)}
        destroyOnClose
      >
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Text>
            Berikan centang biru kepada <b>{verifying?.name}</b>. Centang ini tampil di namanya di seluruh TELISIK; keterangannya terlihat saat
            kursor diarahkan ke centang.
          </Text>
          <Radio.Group value={verifyLabel} onChange={(event) => setVerifyLabel(event.target.value)}>
            <Space direction="vertical">
              {VERIFIED_LABELS.map((item) => (
                <Radio key={item.value} value={item.value}>
                  {item.label}
                </Radio>
              ))}
            </Space>
          </Radio.Group>
        </Space>
      </Modal>

      <Modal
        title={resetting ? `Reset password ${resetting.name}` : ""}
        open={Boolean(resetting)}
        onCancel={() => setResetting(undefined)}
        onOk={resetPassword}
        okText="Simpan password"
        cancelText="Batal"
        confirmLoading={saving}
        destroyOnClose
      >
        <p style={{ marginTop: 0 }}>Password lama langsung tidak berlaku. Kirim password baru ini ke tutor.</p>
        <PasswordInput value={newPassword} onChange={setNewPassword} />
      </Modal>

      <Modal title={editing ? `Program ${editing.name}` : ""} open={Boolean(editing)} onCancel={() => setEditing(undefined)} onOk={savePrograms} okText="Simpan" cancelText="Batal" confirmLoading={saving} destroyOnClose>
        <Select mode="multiple" allowClear showSearch optionFilterProp="label" placeholder="Pilih program" options={programs} value={editPrograms} onChange={setEditPrograms} style={{ width: "100%" }} />
      </Modal>
    </div>
  );
};

export default TutorsScreen;
