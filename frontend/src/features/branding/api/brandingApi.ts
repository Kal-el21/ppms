import axiosInstance from "@/api/axiosInstance";
import type { ApiResponse, Language } from "@/types";

export interface Branding {
  app_name: string;
  company_name: string;
  primary_color: string;
  /** Alamat gambar relatif terhadap alamat API; kosong kalau belum diunggah. */
  logo_url?: string;
  icon_url?: string;
  currency: string;
  locale: string;
  timezone: string;
  /** Bahasa teks untuk user yang belum memilih sendiri. */
  language: Language;
}

export type BrandingSettings = Omit<Branding, "logo_url" | "icon_url">;
export type BrandingImage = "logo" | "icon";

export const brandingApi = {
  get: async () => {
    const res = await axiosInstance.get<ApiResponse<Branding>>("/branding");
    return res.data.data;
  },

  /** Khusus ADMIN: mata uang terkunci begitu ada data biaya. */
  getCurrencyLocked: async () => {
    const res = await axiosInstance.get<ApiResponse<{ currency_locked: boolean }>>("/admin/branding");
    return res.data.data.currency_locked;
  },

  update: async (payload: Partial<BrandingSettings>) => {
    const res = await axiosInstance.put<ApiResponse<Branding>>("/admin/branding", payload);
    return res.data.data;
  },

  uploadImage: async (kind: BrandingImage, file: File) => {
    const formData = new FormData();
    formData.append("file", file);
    const res = await axiosInstance.post<ApiResponse<Branding>>(`/admin/branding/${kind}`, formData, {
      headers: { "Content-Type": "multipart/form-data" },
    });
    return res.data.data;
  },

  deleteImage: async (kind: BrandingImage) => {
    const res = await axiosInstance.delete<ApiResponse<Branding>>(`/admin/branding/${kind}`);
    return res.data.data;
  },
};
