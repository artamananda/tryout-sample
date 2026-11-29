import { httpRequest } from '../helpers/api';

export interface NotificationItem {
  notification_id: string;
  title: string;
  body: string;
  link_url: string;
  category: 'info' | 'blast' | 'payment' | string;
  read_at: string | null;
  created_at: string;
}

export interface NotificationList {
  items: NotificationItem[];
  unread: number;
  total: number;
  page: number;
  limit: number;
}

export const getNotifications = async (page = 1, limit = 20) =>
  (await httpRequest.get('/me/notifications', { params: { page, limit } })).data.payload as NotificationList;

export const getUnreadNotificationCount = async () =>
  ((await httpRequest.get('/me/notifications/unread-count')).data.payload?.unread as number) || 0;

export const markNotificationRead = async (id: string) => httpRequest.post(`/me/notifications/${id}/read`);

export const markAllNotificationsRead = async () => httpRequest.post('/me/notifications/read-all');
