import axios from "axios";
import { getToken } from "../helpers/auth";

// The formation data lives in the cpns-sync service (its own domain). It
// accepts the same admin login token as the TELISIK backend.
const httpRequest = axios.create({
  baseURL: import.meta.env.VITE_CPNS_API_URL || import.meta.env.VITE_BASE_URL,
  timeout: 5 * 60 * 1000,
});
httpRequest.interceptors.request.use((config) => {
  const token = getToken();
  if (token) config.headers.Authorization = "Bearer " + token;
  return config;
});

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
