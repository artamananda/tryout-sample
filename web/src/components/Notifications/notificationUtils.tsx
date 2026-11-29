import { BellOutlined, CreditCardOutlined, NotificationOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import type { NotificationItem } from '../../api/notification';

/** "5 menit lalu", "kemarin 14.20" or a date, like most web apps. */
export const timeAgo = (value: string) => {
  const date = dayjs(value);
  const minutes = dayjs().diff(date, 'minute');
  if (minutes < 1) return 'baru saja';
  if (minutes < 60) return `${minutes} menit lalu`;
  const hours = dayjs().diff(date, 'hour');
  if (hours < 24) return `${hours} jam lalu`;
  if (hours < 48) return `kemarin ${date.format('HH.mm')}`;
  return date.format(date.year() === dayjs().year() ? 'D MMM, HH.mm' : 'D MMM YYYY');
};

export const CATEGORY_STYLE: Record<string, { icon: JSX.Element; color: string; background: string }> = {
  payment: { icon: <CreditCardOutlined />, color: '#16a34a', background: '#dcfce7' },
  blast: { icon: <NotificationOutlined />, color: '#2563eb', background: '#dbeafe' },
  info: { icon: <BellOutlined />, color: '#d97706', background: '#fef3c7' }
};

export const categoryStyle = (item: NotificationItem) => CATEGORY_STYLE[item.category] || CATEGORY_STYLE.info;

/** Opens a notification's link: pages of the app in place, other sites in a new tab. */
export const openNotificationLink = (link: string, navigate: (to: string) => void) => {
  if (!link) return;
  if (link.startsWith('/')) navigate(link);
  else window.open(link, '_blank', 'noopener,noreferrer');
};
