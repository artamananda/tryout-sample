import { httpRequest } from '../helpers/api';

export interface TutorTryout {
  tryout_id: string;
  title: string;
  scoring_mode: string;
  start_time: string;
  end_time: string;
  is_published: boolean;
  questions: number;
  participants: number;
}

export interface TutorProgram {
  program_id: string;
  name: string;
  tryouts: TutorTryout[];
}

export interface TutorReviewQuestion {
  question_id: string;
  local_id: number;
  type: string;
  text: string;
  image_url: string;
  options: string[];
  correct_answer: string;
  option_scores: number[];
  explanation: string;
}

export interface TutorReview {
  tryout_id: string;
  title: string;
  program_name: string;
  scoring_mode: string;
  participants: number;
  questions: TutorReviewQuestion[];
  /** By question id: how many answered, and how many chose each option. */
  stats: Record<string, { answered: number; chosen: number[] }>;
}

export const getTutorPrograms = async () =>
  ((await httpRequest.get('/tutor/programs')).data?.payload ||
    []) as TutorProgram[];

export const getTutorReview = async (tryoutId: string) =>
  (await httpRequest.get(`/tutor/tryouts/${tryoutId}/review`)).data
    ?.payload as TutorReview;
