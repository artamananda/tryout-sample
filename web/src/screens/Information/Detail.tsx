import { useEffect, useState } from 'react';
import { Button, Result, Skeleton, Tag } from 'antd';
import {
  ArrowLeftOutlined,
  ExportOutlined,
  PushpinFilled,
  ShareAltOutlined
} from '@ant-design/icons';
import { Link, useParams } from 'react-router-dom';
import dayjs from 'dayjs';
import { message } from 'antd';
import {
  getInformationBySlug,
  type InformationPost
} from '../../api/information';
import { parseDriveLink } from '../../helpers/googleDrive';
import { KIND, openLabel } from './kinds';
import './Information.css';

/** One document's page: /informasi/<slug>, with the document shown inline. */
const InformationDetailScreen = () => {
  const { slug = '' } = useParams();
  const [post, setPost] = useState<InformationPost | null>();

  useEffect(() => {
    setPost(undefined);
    getInformationBySlug(slug)
      .then(setPost)
      .catch(() => setPost(null));
  }, [slug]);

  // The page title names the document (tab, history, shared links).
  useEffect(() => {
    if (!post) return;
    const previous = document.title;
    document.title = `${post.title} | Informasi TELISIK`;
    return () => {
      document.title = previous;
    };
  }, [post]);

  const back = (
    <Link to="/informasi" className="info-back">
      <ArrowLeftOutlined /> Semua informasi
    </Link>
  );

  if (post === undefined) {
    return (
      <div className="tl-page tl-info-page">
        {back}
        <section className="info-panel info-detail">
          <Skeleton active paragraph={{ rows: 4 }} />
        </section>
      </div>
    );
  }

  if (post === null) {
    return (
      <div className="tl-page tl-info-page">
        {back}
        <section className="info-panel info-detail">
          <Result
            status="404"
            title="Informasi tidak ditemukan"
            subTitle="Informasi ini mungkin sudah dihapus atau alamatnya berubah."
            extra={
              <Link to="/informasi">
                <Button type="primary">Lihat semua informasi</Button>
              </Link>
            }
          />
        </section>
      </div>
    );
  }

  const drive = parseDriveLink(post.link_url);
  const kind = KIND[drive.kind];
  const share = async () => {
    const url = window.location.href;
    try {
      if (navigator.share) {
        await navigator.share({ title: post.title, url });
      } else {
        await navigator.clipboard.writeText(url);
        message.success('Link disalin');
      }
    } catch {
      // closed the share sheet
    }
  };

  return (
    <div className="tl-page tl-info-page">
      {back}
      <article className="info-panel info-detail">
        <header className="info-detail-head">
          <div className={`info-icon kind-${drive.kind}`} aria-hidden="true">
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
              <span>{dayjs(post.published_at).format('D MMMM YYYY')}</span>
              <span className="info-kind">· {kind.label}</span>
            </div>
            <h1 className="info-detail-title">{post.title}</h1>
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
              {openLabel(post.link_label, drive.kind)}
            </Button>
            <Button size="large" icon={<ShareAltOutlined />} onClick={share}>
              Bagikan
            </Button>
          </div>
        </header>

        {drive.previewUrl && (
          <div className="info-embed">
            <iframe
              src={drive.previewUrl}
              title={post.title}
              allow="autoplay"
              loading="lazy"
            />
            <p className="info-preview-note">
              Dokumen tidak tampil? Pastikan kamu login ke Google, atau{' '}
              <a href={post.link_url} target="_blank" rel="noopener noreferrer">
                buka di tab baru <ExportOutlined />
              </a>
            </p>
          </div>
        )}
      </article>
    </div>
  );
};

export default InformationDetailScreen;
