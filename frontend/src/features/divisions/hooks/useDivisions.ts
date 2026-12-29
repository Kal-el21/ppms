import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { divisionApi } from "../api/divisionApi";
import { useToast } from "../../../components/ui/toast";

export function useDivisions() {
  return useQuery({
    queryKey: ["divisions"],
    queryFn: divisionApi.getAll,
  });
}

export function useDivision(id: number) {
  return useQuery({
    queryKey: ["divisions", id],
    queryFn: () => divisionApi.getById(id),
    enabled: !!id,
  });
}

export function useCreateDivision() {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: divisionApi.create,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["divisions"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal membuat divisi", error.friendlyMessage),
  });
}

export function useUpdateDivision() {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: { name: string; description: string } }) =>
      divisionApi.update(id, payload),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["divisions"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal memperbarui divisi", error.friendlyMessage),
  });
}

export function useDeleteDivision() {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: divisionApi.delete,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["divisions"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal menghapus divisi", error.friendlyMessage),
  });
}
