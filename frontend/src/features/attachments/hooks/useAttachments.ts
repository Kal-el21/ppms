import { useQuery, useMutation, useQueryClient, useIsMutating } from "@tanstack/react-query";
import { attachmentApi } from "../api/attachmentApi";
import type { Attachment, EntityType } from "../types";
import { useToast } from "../../../components/ui/toast";

export function useAttachments(entityType: EntityType, entityId: number) {
  return useQuery({
    queryKey: ["attachments", entityType, entityId],
    queryFn: () => attachmentApi.getByEntity(entityType, entityId),
    staleTime: 0, // admin memutuskan request berdasarkan daftar ini, jadi selalu ambil yang terbaru
    enabled: !!entityId,
  });
}

/** Bernilai true selama ada lampiran yang sedang diunggah atau dihapus. */
export function useAttachmentsBusy() {
  return useIsMutating({ mutationKey: ["attachments"] }) > 0;
}

export function useUploadAttachment(entityType: EntityType, entityId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationKey: ["attachments"],
    mutationFn: (file: File) => attachmentApi.upload(file, entityType, entityId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["attachments"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal mengupload file", error.friendlyMessage),
  });
}

export function useDeleteAttachment() {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationKey: ["attachments"],
    mutationFn: (id: number) => attachmentApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["attachments"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal menghapus file", error.friendlyMessage),
  });
}

export function useAttachmentVersions(id: number) {
  return useQuery({
    queryKey: ["attachments", id, "versions"],
    queryFn: () => attachmentApi.getVersions(id),
    enabled: !!id,
  });
}

export function useDownloadAttachment() {
  const toast = useToast();
  return useMutation({
    mutationFn: async ({ id, original_name }: Pick<Attachment, "id" | "original_name">) => {
      const url = URL.createObjectURL(await attachmentApi.download(id));
      const link = document.createElement("a");
      link.href = url;
      link.download = original_name;
      link.click();
      // Ditunda supaya browser sempat mulai menyimpan berkasnya.
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    },
    onError: (error: { friendlyMessage?: string }) =>
      toast.error("Gagal mengunduh file", error.friendlyMessage || "Server tidak bisa dihubungi. Coba lagi."),
  });
}
