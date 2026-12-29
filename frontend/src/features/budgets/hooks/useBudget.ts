import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { budgetApi } from "../api/budgetApi";
import { useToast } from "../../../components/ui/toast";
import type { BudgetType } from "../types";

export function useBudget(projectId: number) {
  return useQuery({
    queryKey: ["projects", projectId, "budget"],
    queryFn: () => budgetApi.getByProject(projectId),
    enabled: !!projectId,
    retry: false, // budget mungkin belum dibuat (404 expected)
  });
}

export function useCreateBudget(projectId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (payload: { allocated_budget: number; budget_type?: any; budget_name?: string }) =>
      budgetApi.create(projectId, payload),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["projects", projectId, "budget"] }),
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal membuat budget", error.friendlyMessage),
  });
}

export function useUpdateBudget(projectId: number, budgetId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (payload: { allocated_budget: number; budget_type?: BudgetType; budget_name?: string; version: number }) =>
      budgetApi.update(projectId, budgetId, payload),
    onSuccess: () => {
      toast.success("Budget berhasil diperbarui");
      // Ditunggu supaya form baru tertutup setelah data terbaru termuat.
      return queryClient.invalidateQueries({ queryKey: ["projects", projectId, "budget"] });
    },
    onError: (error: { friendlyMessage?: string }) => {
      // Muat ulang supaya edit berikutnya memakai versi terbaru.
      queryClient.invalidateQueries({ queryKey: ["projects", projectId, "budget"] });
      toast.error("Gagal memperbarui budget", error.friendlyMessage);
    },
  });
}

export function useTransactions(projectId: number, budgetId: number) {
  return useQuery({
    queryKey: ["projects", projectId, "budget", budgetId, "transactions"],
    queryFn: () => budgetApi.getTransactions(projectId, budgetId),
    enabled: !!projectId && !!budgetId,
  });
}

export function useCreateTransaction(projectId: number, budgetId: number) {
  const queryClient = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (payload: {
      type: string;
      adjustment_type?: string;
      amount: number;
      reason?: string;
      description?: string;
      idempotency_key: string;
    }) => budgetApi.createTransaction(projectId, budgetId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["projects", projectId, "budget"] });
    },
    onError: (error: { friendlyMessage?: string }) => toast.error("Gagal mencatat transaksi", error.friendlyMessage),
  });
}
