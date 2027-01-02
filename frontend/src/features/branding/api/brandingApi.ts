import axiosInstance from "@/api/axiosInstance";
import type { ApiResponse } from "@/types";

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
}

export type BrandingIdentity = Pick<Branding, "app_name" | "company_name" | "primary_color">;
export type BrandingImage = "logo" | "icon";

export const brandingApi = {
  get: async () => {
    const res = await axiosInstance.get<ApiResponse<Branding>>("/branding");
    return res.data.data;
  },

  update: async (payload: Partial<BrandingIdentity>) => {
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
