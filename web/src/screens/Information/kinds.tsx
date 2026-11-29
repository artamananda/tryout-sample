import {
  FileOutlined,
  FileTextOutlined,
  FolderOpenOutlined,
  FundProjectionScreenOutlined,
  LinkOutlined,
  TableOutlined
} from '@ant-design/icons';
import type { DriveKind } from '../../helpers/googleDrive';

/** Icon and label for each kind of document link. */
export const KIND: Record<DriveKind, { icon: JSX.Element; label: string }> = {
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

/** Text of the main button: the admin's label, else by link kind. */
export const openLabel = (label: string, kind: DriveKind) =>
  label || (kind === 'link' ? 'Buka tautan' : 'Buka di Google Drive');
