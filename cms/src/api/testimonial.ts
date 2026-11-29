import { httpRequest } from "../helpers/api";
import type { UserBadges } from "../types/badge.type";

export type Testimonial = {
  testimonial_id: string;
  user_id: string | null;
  name: string;
  subtext: string;
  message: string;
  photo_url: string;
  display_photo_url: string;
  sort_order: number;
  is_published: boolean;
  /** Written by the participant from the web. */
  submitted_by_user?: boolean;
  /** published = on the landing page, pending = written by a participant and waiting for approval, hidden = not shown. */
  status: "published" | "pending" | "hidden";
  badges?: UserBadges;
  account?: { user_id: string; name: string; username: string; email?: string; picture_url: string };
};

export type TestimonialInput = {
  name: string;
  subtext: string;
  message: string;
  photo_url: string;
  user_id: string;
  sort_order: number;
  is_published: boolean;
};

export const apiGetTestimonials = async () =>
  ((await httpRequest.get("/admin/testimonials")).data.payload?.results || []) as Testimonial[];
export const apiCreateTestimonial = async (data: TestimonialInput) => (await httpRequest.post("/admin/testimonials", data)).data.payload;
export const apiUpdateTestimonial = async (id: string, data: TestimonialInput) =>
  (await httpRequest.put(`/admin/testimonials/${id}`, data)).data.payload;
export const apiDeleteTestimonial = async (id: string) => httpRequest.delete(`/admin/testimonials/${id}`);

/** Participant accounts whose name matches, to link a testimonial. */
export const apiSearchParticipants = async (search: string) =>
  ((await httpRequest.get("/user", { params: { role: "user", search } })).data.payload?.results || []) as {
    user_id: string;
    name: string;
    username: string;
    email: string;
    picture_url?: string;
  }[];
