export type DriveKind =
  'folder' | 'document' | 'spreadsheet' | 'presentation' | 'file' | 'link';

export interface DriveLink {
  kind: DriveKind;
  /** Embeddable preview URL, when Google allows one for this link. */
  previewUrl?: string;
}

/** Recognises Google Drive / Docs links and builds their preview URL. */
export function parseDriveLink(raw: string): DriveLink {
  let url: URL;
  try {
    url = new URL(raw);
  } catch {
    return { kind: 'link' };
  }
  const host = url.hostname.replace(/^www\./, '');
  const path = url.pathname;

  if (host === 'drive.google.com') {
    const folder = path.match(/\/folders\/([\w-]+)/);
    if (folder) {
      return {
        kind: 'folder',
        previewUrl: `https://drive.google.com/embeddedfolderview?id=${folder[1]}#list`
      };
    }
    const file = path.match(/\/file\/d\/([\w-]+)/);
    const id =
      file?.[1] ||
      (path === '/open' || path === '/uc' ? url.searchParams.get('id') : null);
    if (id) {
      return {
        kind: 'file',
        previewUrl: `https://drive.google.com/file/d/${id}/preview`
      };
    }
    return { kind: 'folder' };
  }

  if (host === 'docs.google.com') {
    const doc = path.match(
      /^\/(document|spreadsheets|presentation)\/d\/([\w-]+)/
    );
    if (doc) {
      const kind: DriveKind =
        doc[1] === 'document'
          ? 'document'
          : doc[1] === 'spreadsheets'
            ? 'spreadsheet'
            : 'presentation';
      return {
        kind,
        previewUrl: `https://docs.google.com/${doc[1]}/d/${doc[2]}/preview`
      };
    }
  }

  return { kind: 'link' };
}
