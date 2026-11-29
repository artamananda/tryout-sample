import { httpRequest } from '../helpers/api';

export interface GalleryItem {
  gallery_id: string;
  title: string;
  image_url: string;
}

export interface TeamMember {
  member_id: string;
  name: string;
  job: string;
  university: string;
  photo_url: string;
}

// Each list is fetched once per page load and shared by every section that
// shows it (the gallery feeds both the hero collage and the Galeri section).
const cache: Record<string, Promise<unknown[]>> = {};

function loadOnce<T>(path: string): Promise<T[]> {
  if (!cache[path]) {
    cache[path] = httpRequest
      .get(path)
      .then((res) => (res.data?.payload?.results || []) as T[])
      .catch(() => {
        delete cache[path]; // try again on the next visit
        return [];
      });
  }
  return cache[path] as Promise<T[]>;
}

export const loadGallery = () => loadOnce<GalleryItem>('/public/gallery');
export const loadTeam = () => loadOnce<TeamMember>('/public/team');
