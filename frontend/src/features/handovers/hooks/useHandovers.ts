import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { handoverApi } from "../api/handoverApi";
import { useToast } from "../../../components/ui/toast";

export function useHandovers(projectId: number, status?: string) {
  return useQuery({
    queryKey: ["projects", projectId, "handovers", status],
    queryFn: () => handoverApi.getByProject(projectId, status),
    enabled: !!projectId,
  });
}

export function useCreateHandover(projectId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (payload: { receiver_id?: number; description: string; delivery_date?: string; delivery_time?: string }) =>
      handoverApi.create(projectId, payload),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["projects", projectId, "handovers"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal mengirim serah terima", error.friendlyMessage),
  });
}

export function useMarkReceived(projectId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: ({ handoverId, version }: { handoverId: number; version: number }) =>
      handoverApi.markReceived(projectId, handoverId, version),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["projects", projectId, "handovers"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal menerima serah terima", error.friendlyMessage),
  });
}

export function useMarkReturned(projectId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: ({ handoverId, reason, version }: { handoverId: number; reason: string; version: number }) =>
      handoverApi.markReturned(projectId, handoverId, reason, version),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["projects", projectId, "handovers"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal mengembalikan serah terima", error.friendlyMessage),
  });
}
