import { httpRequest } from '../helpers/api';
import type { UserBadges } from '../types/badge.type';

export interface PublicTestimonial {
  testimonial_id: string;
  name: string;
  subtext: string;
  message: string;
  display_photo_url: string;
  badges?: UserBadges;
}

export interface MyTestimonial {
  testimonial_id: string;
  name: string;
  subtext: string;
  message: string;
  is_published: boolean;
  /** published = on the landing page, pending = waiting for an admin, hidden = not approved. */
  status: 'published' | 'pending' | 'hidden';
  created_at: string;
  updated_at: string;
}

export const getPublicTestimonials = async () =>
  ((await httpRequest.get('/public/testimonials')).data?.payload?.results ||
    []) as PublicTestimonial[];

let landingRequest: Promise<PublicTestimonial[]> | undefined;

/**
 * The landing page's testimonials, fetched once per page load and shared by
 * the section and the navigation link. Resolves to [] on failure.
 */
export const loadLandingTestimonials = () => {
  if (!landingRequest) {
    landingRequest = getPublicTestimonials().catch(() => {
      landingRequest = undefined; // try again on the next visit
      return [];
    });
  }
  return landingRequest;
};

export const getMyTestimonial = async () =>
  ((await httpRequest.get('/me/testimonial')).data?.payload ||
    null) as MyTestimonial | null;

export const saveMyTestimonial = async (data: {
  message: string;
  subtext: string;
}) =>
  (await httpRequest.put('/me/testimonial', data)).data
    ?.payload as MyTestimonial;

export const deleteMyTestimonial = async () =>
  httpRequest.delete('/me/testimonial');
