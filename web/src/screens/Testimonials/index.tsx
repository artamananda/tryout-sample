import { useEffect, useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Empty,
  Form,
  Input,
  Modal,
  Skeleton,
  Tag,
  message
} from 'antd';
import {
  CheckCircleFilled,
  ClockCircleOutlined,
  DeleteOutlined,
  EditOutlined,
  EyeInvisibleOutlined,
  ExportOutlined
} from '@ant-design/icons';
import { Link } from 'react-router-dom';
import PageHeader from '../../components/kit/PageHeader';
import TestimonialCard from '../../components/Home/TestimonialCard';
import {
  deleteMyTestimonial,
  getMyTestimonial,
  getPublicTestimonials,
  saveMyTestimonial,
  type MyTestimonial,
  type PublicTestimonial
} from '../../api/testimonial';
import { getMyProfile } from '../../api/profile';
import { getErrorMessage } from '../../helpers/errorMessage';
import type { UserProperties } from '../../types/user.type';
import './Testimonials.css';

const MIN_LENGTH = 20;

type FormValues = { message: string; subtext: string };

/**
 * The participant's own testimonial (write, edit, remove) and everyone else's.
 * A saved testimonial shows on the landing page right away.
 */
const TestimonialsScreen = () => {
  const [form] = Form.useForm<FormValues>();
  const [profile, setProfile] = useState<UserProperties>();
  const [mine, setMine] = useState<MyTestimonial | null>(null);
  const [others, setOthers] = useState<PublicTestimonial[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState(false);
  const [saving, setSaving] = useState(false);
  const draft = Form.useWatch([], form);

  const loadOthers = (exclude?: string) =>
    getPublicTestimonials()
      .then((list) =>
        setOthers(list.filter((item) => item.testimonial_id !== exclude))
      )
      .catch(() => undefined);

  useEffect(() => {
    Promise.all([
      getMyProfile().catch(() => undefined),
      getMyTestimonial().catch(() => null)
    ])
      .then(([user, own]) => {
        setProfile(user);
        setMine(own);
        setEditing(!own);
        return loadOthers(own?.testimonial_id);
      })
      .finally(() => setLoading(false));
  }, []);

  const startEdit = () => {
    form.setFieldsValue({
      message: mine?.message || '',
      subtext: mine?.subtext || ''
    });
    setEditing(true);
  };

  const submit = async (values: FormValues) => {
    setSaving(true);
    try {
      const saved = await saveMyTestimonial({
        message: values.message,
        subtext: values.subtext || ''
      });
      if (saved.status === 'pending') {
        message.success(
          'Terima kasih! Testimonimu terkirim dan akan tampil setelah disetujui admin'
        );
      } else {
        message.info('Tidak ada perubahan');
      }
      setMine(saved);
      setEditing(false);
    } catch (err) {
      message.error(getErrorMessage(err, 'Gagal menyimpan testimoni'));
    } finally {
      setSaving(false);
    }
  };

  const remove = () =>
    Modal.confirm({
      title: 'Hapus testimoni?',
      content:
        'Testimonimu akan hilang dari halaman utama. Kamu bisa menulis lagi kapan saja.',
      okText: 'Hapus',
      okButtonProps: { danger: true },
      cancelText: 'Batal',
      onOk: async () => {
        try {
          await deleteMyTestimonial();
          message.success('Testimoni dihapus');
          setMine(null);
          form.resetFields();
          setEditing(true);
        } catch (err) {
          message.error(getErrorMessage(err, 'Gagal menghapus testimoni'));
        }
      }
    });

  const name = profile?.name || mine?.name || 'Nama kamu';
  const photo = profile?.picture_url || '';

  return (
    <div className="tl-page tl-testimonial-page">
      <PageHeader
        title="Testimoni"
        subtitle="Ceritakan pengalamanmu belajar di TELISIK. Testimonimu tampil di halaman utama setelah disetujui admin."
      />

      <Card title="Testimoni kamu">
        {loading ? (
          <Skeleton active paragraph={{ rows: 4 }} />
        ) : editing ? (
          <div className="tt-editor">
            <Form
              form={form}
              layout="vertical"
              onFinish={submit}
              initialValues={{ message: '', subtext: '' }}
              requiredMark={false}
            >
              <Form.Item
                name="message"
                label="Testimoni"
                rules={[
                  { required: true, message: 'Tulis testimonimu dulu' },
                  {
                    min: MIN_LENGTH,
                    message: `Minimal ${MIN_LENGTH} karakter`,
                    transform: (value: string) => value?.trim()
                  }
                ]}
              >
                <Input.TextArea
                  rows={6}
                  maxLength={1000}
                  showCount
                  placeholder="Apa yang paling membantu kamu? Tryout, pembahasan, ranking, atau kelasnya?"
                />
              </Form.Item>
              <Form.Item
                name="subtext"
                label="Keterangan (opsional)"
                extra="Misalnya program yang kamu ikuti atau kampus/instansi tujuan yang sudah kamu raih."
              >
                <Input
                  maxLength={150}
                  placeholder="Contoh: Peserta Tryout SKD CPNS 2026"
                />
              </Form.Item>
              <p className="tt-note">
                Nama, foto, dan lencana diambil dari{' '}
                <Link to="/profile">profil kamu</Link>. Testimoni ditinjau admin
                dulu sebelum tampil di halaman utama.
              </p>
              {mine?.status === 'published' && (
                <Alert
                  type="info"
                  showIcon
                  className="tt-reapproval"
                  message="Perubahan perlu disetujui ulang"
                  description="Setelah disimpan, testimonimu tidak tampil di halaman utama sampai admin menyetujui perubahannya."
                />
              )}
              <div className="tt-actions">
                {mine && (
                  <Button onClick={() => setEditing(false)}>Batal</Button>
                )}
                <Button type="primary" htmlType="submit" loading={saving}>
                  {mine ? 'Simpan perubahan' : 'Kirim testimoni'}
                </Button>
              </div>
            </Form>
            <div className="tt-preview">
              <span className="tt-preview-label">Pratinjau</span>
              <TestimonialCard
                userId={profile?.user_id}
                name={name}
                photo={photo}
                subtext={draft?.subtext?.trim() || ''}
                message={
                  draft?.message?.trim() || 'Testimonimu akan tampil di sini.'
                }
                className={
                  draft?.message?.trim() ? undefined : 'is-placeholder'
                }
              />
            </div>
          </div>
        ) : (
          mine && (
            <div className="tt-mine">
              <TestimonialCard
                userId={profile?.user_id}
                name={name}
                photo={photo}
                subtext={mine.subtext}
                message={mine.message}
              />
              <div className="tt-mine-side">
                {mine.status === 'published' && (
                  <Tag
                    icon={<CheckCircleFilled />}
                    color="success"
                    className="tt-status"
                  >
                    Tampil di halaman utama
                  </Tag>
                )}
                {mine.status === 'pending' && (
                  <Alert
                    type="info"
                    showIcon
                    icon={<ClockCircleOutlined />}
                    message="Menunggu persetujuan admin"
                    description="Testimonimu akan tampil di halaman utama setelah disetujui. Kamu akan mendapat notifikasi."
                  />
                )}
                {mine.status === 'hidden' && (
                  <Alert
                    type="warning"
                    showIcon
                    icon={<EyeInvisibleOutlined />}
                    message="Belum disetujui untuk tampil"
                    description="Testimoni ini tidak tampil di halaman utama. Kamu bisa mengeditnya lalu mengirim ulang untuk ditinjau."
                  />
                )}
                <div className="tt-actions">
                  <Button icon={<EditOutlined />} onClick={startEdit}>
                    Edit
                  </Button>
                  <Button danger icon={<DeleteOutlined />} onClick={remove}>
                    Hapus
                  </Button>
                  {mine.status === 'published' && (
                    <Button
                      type="link"
                      icon={<ExportOutlined />}
                      href="/#testimonials"
                      target="_blank"
                    >
                      Lihat di halaman utama
                    </Button>
                  )}
                </div>
              </div>
            </div>
          )
        )}
      </Card>

      <Card title="Testimoni peserta lain">
        {loading ? (
          <Skeleton active />
        ) : others.length ? (
          <div className="tm-wall tt-wall">
            {others.map((item) => (
              <TestimonialCard
                key={item.testimonial_id}
                name={item.name}
                subtext={item.subtext}
                message={item.message}
                photo={item.display_photo_url}
                badges={item.badges}
              />
            ))}
          </div>
        ) : (
          <Empty description="Belum ada testimoni lain" />
        )}
      </Card>
    </div>
  );
};

export default TestimonialsScreen;
