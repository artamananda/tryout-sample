import { useCallback, useEffect, useState } from 'react';
import { Badge, Button, Empty, Popover, Spin, Typography } from 'antd';
import { BellOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import {
  getNotifications,
  getUnreadNotificationCount,
  markAllNotificationsRead,
  markNotificationRead,
  type NotificationItem
} from '../../api/notification';
import { categoryStyle, openNotificationLink, timeAgo } from './notificationUtils';
import './Notifications.css';

const { Text } = Typography;
const POLL_MS = 60_000;

/** One notification row, shared by the bell menu and the notifications page. */
export const NotificationRow = ({ item, onOpen }: { item: NotificationItem; onOpen: (item: NotificationItem) => void }) => {
  const style = categoryStyle(item);
  return (
    <button type="button" className={`tl-notif-row${item.read_at ? '' : ' is-unread'}`} onClick={() => onOpen(item)}>
      <span className="tl-notif-icon" style={{ color: style.color, background: style.background }}>
        {style.icon}
      </span>
      <span className="tl-notif-text">
        <span className="tl-notif-title">{item.title}</span>
        {item.body && <span className="tl-notif-body">{item.body}</span>}
        <span className="tl-notif-time">{timeAgo(item.created_at)}</span>
      </span>
      {!item.read_at && <span className="tl-notif-dot" aria-label="Belum dibaca" />}
    </button>
  );
};

/** Bell in the header: unread count, latest notifications, mark as read. */
const NotificationBell = () => {
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [unread, setUnread] = useState(0);
  const [items, setItems] = useState<NotificationItem[]>([]);
  const [loading, setLoading] = useState(false);

  const refreshCount = useCallback(() => {
    getUnreadNotificationCount()
      .then(setUnread)
      .catch(() => undefined);
  }, []);

  // Poll while the tab is visible and refresh when the user comes back to it.
  useEffect(() => {
    refreshCount();
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') refreshCount();
    }, POLL_MS);
    window.addEventListener('focus', refreshCount);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener('focus', refreshCount);
    };
  }, [refreshCount]);

  const loadList = () => {
    setLoading(true);
    getNotifications(1, 8)
      .then((list) => {
        setItems(list.items);
        setUnread(list.unread);
      })
      .catch(() => undefined)
      .finally(() => setLoading(false));
  };

  const onOpenChange = (value: boolean) => {
    setOpen(value);
    if (value) loadList();
  };

  const openItem = (item: NotificationItem) => {
    if (!item.read_at) {
      markNotificationRead(item.notification_id).catch(() => undefined);
      setItems((list) => list.map((n) => (n.notification_id === item.notification_id ? { ...n, read_at: new Date().toISOString() } : n)));
      setUnread((count) => Math.max(0, count - 1));
    }
    setOpen(false);
    openNotificationLink(item.link_url, navigate);
  };

  const readAll = () => {
    markAllNotificationsRead().catch(() => undefined);
    setItems((list) => list.map((n) => ({ ...n, read_at: n.read_at || new Date().toISOString() })));
    setUnread(0);
  };

  const content = (
    <div className="tl-notif-panel">
      <div className="tl-notif-head">
        <Text strong>Notifikasi</Text>
        {unread > 0 && (
          <Button type="link" size="small" onClick={readAll} style={{ paddingInline: 0 }}>
            Tandai semua dibaca
          </Button>
        )}
      </div>
      <div className="tl-notif-list">
        {loading && !items.length ? (
          <div style={{ padding: 32, textAlign: 'center' }}>
            <Spin />
          </div>
        ) : items.length ? (
          items.map((item) => <NotificationRow key={item.notification_id} item={item} onOpen={openItem} />)
        ) : (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="Belum ada notifikasi" style={{ padding: '16px 0' }} />
        )}
      </div>
      <Button
        type="text"
        block
        className="tl-notif-all"
        onClick={() => {
          setOpen(false);
          navigate('/notifikasi');
        }}
      >
        Lihat semua notifikasi
      </Button>
    </div>
  );

  return (
    <Popover
      content={content}
      trigger="click"
      placement="bottomRight"
      open={open}
      onOpenChange={onOpenChange}
      arrow={false}
      overlayInnerStyle={{ padding: 0 }}
    >
      <Button
        type="text"
        shape="circle"
        aria-label={unread ? `Notifikasi, ${unread} belum dibaca` : 'Notifikasi'}
        icon={
          <Badge count={unread} size="small" overflowCount={99} offset={[2, -2]}>
            <BellOutlined style={{ fontSize: 20 }} />
          </Badge>
        }
      />
    </Popover>
  );
};

export default NotificationBell;
