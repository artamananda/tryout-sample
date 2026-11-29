import { useEffect, useMemo, useState } from 'react';
import { Button, Empty, Modal, Segmented, Skeleton, Tag } from 'antd';
import {
  EyeOutlined,
  FileOutlined,
  FileTextOutlined,
  FolderOpenOutlined,
  FundProjectionScreenOutlined,
  LinkOutlined,
  PushpinFilled,
  TableOutlined
} from '@ant-design/icons';
import { useLocation } from 'react-router-dom';
import dayjs from 'dayjs';
import PageHeader from '../../components/kit/PageHeader';
import { getInformation, type InformationPost } from '../../api/information';
import { parseDriveLink, type DriveKind } from '../../helpers/googleDrive';
import './Information.css';

const KIND: Record<DriveKind, { icon: JSX.Element; label: string }> = {
  folder: { icon: <FolderOpenOutlined />, label: 'Folder Google Drive' },
  file: { icon: <FileOutlined />, label: 'File Google Drive' },
  document: { icon: <FileTextOutlined />, label: 'Google Docs' },
  spreadsheet: { icon: <TableOutlined />, label: 'Google Sheets' },
  presentation: {
    icon: <FundProjectionScreenOutlined />,
    label: 'Google Slides'
  },
  link: { icon: <LinkOutlined />, label: 'Tautan' }
};

const ALL = '__all__';

/** Public page with the latest documents (formasi, informasi umum, ...). */
const InformationScreen = () => {
  const location = useLocation();
  const [posts, setPosts] = useState<InformationPost[]>();
  const [category, setCategory] = useState(ALL);
  const [preview, setPreview] = useState<{ title: string; url: string }>();

  useEffect(() => {
    getInformation()
      .then(setPosts)
      .catch(() => setPosts([]));
  }, []);

  // A notification links to /informasi#info-<id>: bring that post into view.
  const focusId = location.hash.startsWith('#info-')
    ? location.hash.slice(6)
    : '';
  useEffect(() => {
    if (!posts || !focusId) return;
    document
      .getElementById(`info-${focusId}`)
      ?.scrollIntoView({ behavior: 'smooth', block: 'center' });
  }, [posts, focusId]);

  const categories = useMemo(
    () =>
      Array.from(
        new Set((posts || []).map((post) => post.category).filter(Boolean))
      ),
    [posts]
  );
  const visible = (posts || []).filter(
    (post) => category === ALL || post.category === category
  );

  return (
    <div className="tl-page tl-info-page">
      <PageHeader
        title="Informasi"
        subtitle="Dokumen dan pengumuman terbaru, seperti formasi CPNS dan informasi umum seleksi."
      />

      <section className="info-panel">
        <header className="info-panel-head">
          <div>
            <h2 className="info-panel-title">Dokumen terbaru</h2>
            {posts && (
              <span className="info-panel-count">{visible.length} dokumen</span>
            )}
          </div>
          {categories.length > 1 && (
            <Segmented
              className="info-filter"
              value={category}
              onChange={(value) => setCategory(String(value))}
              options={[
                { label: 'Semua', value: ALL },
                ...categories.map((name) => ({ label: name, value: name }))
              ]}
            />
          )}
        </header>

        {!posts ? (
          [0, 1, 2].map((index) => (
            <div key={index} className="info-row">
              <Skeleton active avatar paragraph={{ rows: 2 }} />
            </div>
          ))
        ) : visible.length ? (
          visible.map((post) => {
            const drive = parseDriveLink(post.link_url);
            const kind = KIND[drive.kind];
            return (
              <article
                key={post.information_id}
                id={`info-${post.information_id}`}
                className={`info-row${post.is_pinned ? ' is-pinned' : ''}${focusId === post.information_id ? ' is-focus' : ''}`}
              >
                <div
                  className={`info-icon kind-${drive.kind}`}
                  aria-hidden="true"
                >
                  {kind.icon}
                </div>
                <div className="info-body">
                  <div className="info-meta">
                    {post.is_pinned && (
                      <Tag icon={<PushpinFilled />} color="blue">
                        Disematkan
                      </Tag>
                    )}
                    {post.category && <Tag>{post.category}</Tag>}
                    <span>
                      {dayjs(post.published_at).format('D MMMM YYYY')}
                    </span>
                    <span className="info-kind">· {kind.label}</span>
                  </div>
                  <h3 className="info-title">{post.title}</h3>
                  {post.description && (
                    <p className="info-desc">{post.description}</p>
                  )}
                </div>
                <div className="info-actions">
                  <Button
                    type="primary"
                    size="large"
                    icon={kind.icon}
                    href={post.link_url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {post.link_label ||
                      (drive.kind === 'link'
                        ? 'Buka tautan'
                        : 'Buka di Google Drive')}
                  </Button>
                  {drive.previewUrl && (
                    <Button
                      size="large"
                      icon={<EyeOutlined />}
                      onClick={() =>
                        setPreview({
                          title: post.title,
                          url: drive.previewUrl!
                        })
                      }
                    >
                      Lihat di sini
                    </Button>
                  )}
                </div>
              </article>
            );
          })
        ) : (
          <div className="info-empty">
            <Empty description="Belum ada informasi. Nantikan pengumuman terbaru di sini." />
          </div>
        )}
      </section>

      <Modal
        open={Boolean(preview)}
        title={preview?.title}
        onCancel={() => setPreview(undefined)}
        footer={null}
        width={960}
        className="info-preview"
        destroyOnClose
      >
        {preview && (
          <>
            <iframe src={preview.url} title={preview.title} allow="autoplay" />
            <p className="info-preview-note">
              Tidak tampil? Dokumen mungkin belum dibagikan untuk umum.{' '}
              <a
                href={preview.url.replace('/preview', '/view')}
                target="_blank"
                rel="noopener noreferrer"
              >
                Buka di tab baru
              </a>
            </p>
          </>
        )}
      </Modal>
    </div>
  );
};

export default InformationScreen;
