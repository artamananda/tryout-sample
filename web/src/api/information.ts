import { httpRequest } from '../helpers/api';

export interface InformationPost {
  information_id: string;
  title: string;
  /** Address of the post's page: /informasi/<slug>. */
  slug: string;
  category: string;
  description: string;
  link_url: string;
  link_label: string;
  is_pinned: boolean;
  published_at: string;
}

export const getInformation = async () =>
  ((await httpRequest.get('/public/information')).data?.payload?.results ||
    []) as InformationPost[];

export const getInformationBySlug = async (slug: string) =>
  (await httpRequest.get(`/public/information/${encodeURIComponent(slug)}`))
    .data?.payload as InformationPost;
