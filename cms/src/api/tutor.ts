import { httpRequest } from "../helpers/api";
import type { UserBadges } from "../types/badge.type";

export type Tutor = {
  user_id: string;
  username: string;
  name: string;
  email: string;
  picture_url: string;
  badges?: UserBadges;
  programs: { program_id: string; name: string }[];
  created_at: string;
};

export type CreateTutorInput = { name: string; username: string; email: string; password: string; program_ids: string[] };

export const apiGetTutors = async () => ((await httpRequest.get("/admin/tutors")).data.payload?.results || []) as Tutor[];
export const apiCreateTutor = async (data: CreateTutorInput) => (await httpRequest.post("/admin/tutors", data)).data.payload as Tutor;
export const apiPromoteTutor = async (user_id: string, program_ids: string[]) =>
  (await httpRequest.post("/admin/tutors/promote", { user_id, program_ids })).data.payload as Tutor;
export const apiSetTutorPrograms = async (id: string, program_ids: string[]) =>
  (await httpRequest.put(`/admin/tutors/${id}/programs`, { program_ids })).data.payload as Tutor;
export const apiResetTutorPassword = async (id: string, password: string) => httpRequest.put(`/admin/tutors/${id}/password`, { password });
export const apiRevokeTutor = async (id: string) => httpRequest.delete(`/admin/tutors/${id}`);
