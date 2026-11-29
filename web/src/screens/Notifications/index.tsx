import { useEffect, useState } from 'react';
import { Button, Card, Empty, Pagination, Segmented, Skeleton } from 'antd';
import { CheckOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import PageHeader from '../../components/kit/PageHeader';
import { NotificationRow } from '../../components/Notifications/NotificationBell';
import { openNotificationLink } from '../../components/Notifications/notificationUtils';
import {
  getNotifications,
  markAllNotificationsRead,
  markNotificationRead,
  type NotificationItem,
  type NotificationList
} from '../../api/notification';
import '../../components/Notifications/Notifications.css';

const PAGE_SIZE = 20;

/** All notifications of the user, newest first. */
const NotificationsScreen = () => {
  const navigate = useNavigate();
  const [data, setData] = useState<NotificationList>();
  const [page, setPage] = useState(1);
  const [filter, setFilter] = useState<'all' | 'unread'>('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    getNotifications(page, PAGE_SIZE)
      .then(setData)
      .catch(() => undefined)
      .finally(() => setLoading(false));
  }, [page]);

  const markLocal = (id?: string) =>
    setData((current) =>
      current
        ? {
            ...current,
            unread: id ? Math.max(0, current.unread - 1) : 0,
            items: current.items.map((n) => (!id || n.notification_id === id ? { ...n, read_at: n.read_at || new Date().toISOString() } : n))
          }
        : current
    );

  const openItem = (item: NotificationItem) => {
    if (!item.read_at) {
      markNotificationRead(item.notification_id).catch(() => undefined);
      markLocal(item.notification_id);
    }
    openNotificationLink(item.link_url, navigate);
  };

  const readAll = () => {
    markAllNotificationsRead().catch(() => undefined);
    markLocal();
  };

  const items = (data?.items || []).filter((item) => filter === 'all' || !item.read_at);

  return (
    <div className="tl-page tl-notif-page" style={{ maxWidth: 820, margin: '0 auto', width: '100%' }}>
      <PageHeader
        title="Notifikasi"
        subtitle={data ? `${data.unread} belum dibaca` : undefined}
        extra={
          <>
            <Segmented
              value={filter}
              onChange={(value) => setFilter(value as 'all' | 'unread')}
              options={[
                { label: 'Semua', value: 'all' },
                { label: 'Belum dibaca', value: 'unread' }
              ]}
            />
            <Button icon={<CheckOutlined />} disabled={!data?.unread} onClick={readAll}>
              Tandai semua dibaca
            </Button>
          </>
        }
      />
      <Card className="tl-card" bodyStyle={{ padding: 0, overflow: 'hidden', borderRadius: 14 }}>
        {loading && !data ? (
          <div style={{ padding: 24 }}>
            <Skeleton active avatar paragraph={{ rows: 4 }} />
          </div>
        ) : items.length ? (
          items.map((item) => <NotificationRow key={item.notification_id} item={item} onOpen={openItem} />)
        ) : (
          <Empty
            style={{ padding: 40 }}
            description={filter === 'unread' ? 'Semua notifikasi sudah dibaca' : 'Belum ada notifikasi'}
          />
        )}
      </Card>
      {data && data.total > PAGE_SIZE && (
        <div style={{ display: 'flex', justifyContent: 'center' }}>
          <Pagination current={page} pageSize={PAGE_SIZE} total={data.total} onChange={setPage} showSizeChanger={false} />
        </div>
      )}
    </div>
  );
};

export default NotificationsScreen;
