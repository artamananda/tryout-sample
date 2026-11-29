import { httpRequest } from "../helpers/api";

export type BlastChannel = "web" | "email";

export type BlastRequest = {
  title: string;
  message: string;
  link_url?: string;
  link_label?: string;
  email_subject?: string;
  channels: BlastChannel[];
  audience: "all" | "program";
  program_id?: string;
  package_codes?: string[];
};

export type Blast = BlastRequest & {
  blast_id: string;
  status: "SENDING" | "SENT" | "FAILED";
  recipients: number;
  web_sent: number;
  email_sent: number;
  email_failed: number;
  created_at: string;
  finished_at?: string | null;
};

export const apiPreviewBlast = async (data: BlastRequest) =>
  (await httpRequest.post("/admin/blasts/preview", data)).data.payload as { recipients: number; email_recipients: number };

export const apiPreviewBlastEmail = async (data: BlastRequest) =>
  (await httpRequest.post("/admin/blasts/preview-email", data)).data.payload as { subject: string; html: string };

export const apiSendBlastTestEmail = async (data: BlastRequest) =>
  (await httpRequest.post("/admin/blasts/test-email", data)).data.payload as { sent_to: string };

export const apiSendBlast = async (data: BlastRequest) => (await httpRequest.post("/admin/blasts", data)).data.payload as Blast;

export const apiGetBlasts = async () => ((await httpRequest.get("/admin/blasts")).data.payload?.results || []) as Blast[];
