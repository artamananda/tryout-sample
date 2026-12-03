import { httpRequest } from "../helpers/api";

export type CPNSStatus = {
  ready: boolean;
  version: string;
  fetched_at: string | null;
  total_formasi: number;
  total_kebutuhan: number;
  data_bytes: number;
  data_gzip_bytes: number;
  refreshing: boolean;
  last_attempt_at: string | null;
  last_error: string;
  source_url: string;
};

export const apiGetCPNSStatus = async () => (await httpRequest.get("/admin/cpns-2026/status")).data.payload as CPNSStatus;
export const apiRefreshCPNS = async () => (await httpRequest.post("/admin/cpns-2026/refresh")).data.payload as CPNSStatus;
