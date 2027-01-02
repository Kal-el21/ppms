import axiosInstance from "@/api/axiosInstance";
import type { ApiResponse } from "@/types";

export interface Branding {
  app_name: string;
  company_name: string;
  primary_color: string;
  /** Alamat gambar relatif terhadap alamat API; kosong kalau belum diunggah. */
  logo_url?: string;
  icon_url?: string;
}

export const brandingApi = {
  get: async () => {
    const res = await axiosInstance.get<ApiResponse<Branding>>("/branding");
    return res.data.data;
  },
};
