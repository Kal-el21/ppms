import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { AxiosError } from "axios";
import { useToast } from "@/components/ui/toast";
import { brandingApi, type Branding, type BrandingImage } from "../api/brandingApi";

type ApiError = AxiosError<{ code?: string }> & { friendlyMessage?: string };

export const imageLabels: Record<BrandingImage, string> = { logo: "Logo", icon: "Ikon" };

function useSaveBranding() {
  const queryClient = useQueryClient();
  return async (branding: Branding) => {
    // Bacaan yang masih berjalan memuat data lama, jadi tidak boleh menimpa hasil simpan.
    await queryClient.cancelQueries({ queryKey: ["branding"] });
    queryClient.setQueryData(["branding"], branding);
  };
}

/** `undefined` selama belum diketahui. Selalu dibaca ulang karena budget bisa dibuat dari halaman lain. */
export function useCurrencyLocked() {
  return useQuery({ queryKey: ["currency-locked"], queryFn: brandingApi.getCurrencyLocked, staleTime: 0 }).data;
}

export function useUpdateBranding() {
  const queryClient = useQueryClient();
  const toast = useToast();
  const save = useSaveBranding();

  return useMutation({
    mutationFn: brandingApi.update,
    onSuccess: async (branding) => {
      await save(branding);
      toast.success("Pengaturan aplikasi berhasil disimpan");
    },
    onError: (error: ApiError) => {
      toast.error("Gagal menyimpan pengaturan aplikasi", error.friendlyMessage);
      queryClient.invalidateQueries({ queryKey: ["currency-locked"] });
    },
  });
}

export function useUploadBrandingImage(kind: BrandingImage) {
  const toast = useToast();
  const save = useSaveBranding();

  return useMutation({
    mutationFn: (file: File) => brandingApi.uploadImage(kind, file),
    onSuccess: async (branding) => {
      await save(branding);
      toast.success(`${imageLabels[kind]} berhasil diganti`);
    },
    onError: (error: ApiError) => {
      const tooLarge = error.response?.data?.code === "FILE_TOO_LARGE";
      toast.error(`Gagal mengunggah ${imageLabels[kind].toLowerCase()}`, tooLarge ? "Ukuran gambar maksimal 2MB." : error.friendlyMessage);
    },
  });
}

export function useDeleteBrandingImage(kind: BrandingImage) {
  const toast = useToast();
  const save = useSaveBranding();

  return useMutation({
    mutationFn: () => brandingApi.deleteImage(kind),
    onSuccess: async (branding) => {
      await save(branding);
      toast.success(`${imageLabels[kind]} berhasil dihapus`);
    },
    onError: (error: ApiError) => {
      toast.error(`Gagal menghapus ${imageLabels[kind].toLowerCase()}`, error.friendlyMessage);
    },
  });
}
