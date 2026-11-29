import { httpRequest } from "../helpers/api";

export type GalleryItem = {
  gallery_id: string;
  title: string;
  image_url: string;
  sort_order: number;
  is_published: boolean;
  created_at: string;
  updated_at: string;
};
export type GalleryInput = { title: string; sort_order: number; is_published: boolean };

export type TeamMember = {
  member_id: string;
  name: string;
  job: string;
  university: string;
  photo_url: string;
  sort_order: number;
  is_published: boolean;
  created_at: string;
  updated_at: string;
};
export type TeamInput = { name: string; job: string; university: string; sort_order: number; is_published: boolean };

const upload = async <T,>(path: string, file: File) => {
  const formData = new FormData();
  formData.append("file", file);
  return (await httpRequest.put(path, formData, { headers: { "Content-Type": "multipart/form-data" } })).data.payload as T;
};

export const apiGetGallery = async () => ((await httpRequest.get("/admin/gallery")).data.payload?.results || []) as GalleryItem[];
export const apiCreateGallery = async (data: GalleryInput) => (await httpRequest.post("/admin/gallery", data)).data.payload as GalleryItem;
export const apiUpdateGallery = async (id: string, data: GalleryInput) => (await httpRequest.put(`/admin/gallery/${id}`, data)).data.payload as GalleryItem;
export const apiUploadGalleryImage = (id: string, file: File) => upload<GalleryItem>(`/admin/gallery/${id}/image`, file);
export const apiDeleteGallery = async (id: string) => httpRequest.delete(`/admin/gallery/${id}`);

export const apiGetTeam = async () => ((await httpRequest.get("/admin/team")).data.payload?.results || []) as TeamMember[];
export const apiCreateMember = async (data: TeamInput) => (await httpRequest.post("/admin/team", data)).data.payload as TeamMember;
export const apiUpdateMember = async (id: string, data: TeamInput) => (await httpRequest.put(`/admin/team/${id}`, data)).data.payload as TeamMember;
export const apiUploadMemberPhoto = (id: string, file: File) => upload<TeamMember>(`/admin/team/${id}/photo`, file);
export const apiDeleteMember = async (id: string) => httpRequest.delete(`/admin/team/${id}`);
