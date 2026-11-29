import { httpRequest } from "../helpers/api";

export type InformationPost = {
  information_id: string;
  title: string;
  /** Page address on the web: /informasi/<slug>. */
  slug: string;
  category: string;
  description: string;
  link_url: string;
  link_label: string;
  is_pinned: boolean;
  is_published: boolean;
  published_at: string;
  created_at: string;
  updated_at: string;
};

export type InformationInput = {
  title: string;
  /** Empty: made from the title (new) or kept (existing). */
  slug: string;
  category: string;
  description: string;
  link_url: string;
  link_label: string;
  is_pinned: boolean;
  is_published: boolean;
  /** RFC 3339; empty keeps the current date. */
  published_at: string;
};

export const apiGetInformation = async () => {
  const payload = (await httpRequest.get("/admin/information")).data.payload || {};
  return { items: (payload.results || []) as InformationPost[], categories: (payload.categories || []) as string[] };
};
export const apiCreateInformation = async (data: InformationInput) =>
  (await httpRequest.post("/admin/information", data)).data.payload as InformationPost;
export const apiUpdateInformation = async (id: string, data: InformationInput) =>
  (await httpRequest.put(`/admin/information/${id}`, data)).data.payload as InformationPost;
export const apiDeleteInformation = async (id: string) => httpRequest.delete(`/admin/information/${id}`);
