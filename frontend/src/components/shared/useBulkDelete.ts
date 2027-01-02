import { useState } from "react";

/**
 * Alur hapus beberapa baris lewat ConfirmDeleteDialog. Kegagalan sudah diberitahukan oleh mutasinya;
 * di sini penghapusan dihentikan dan pilihan dikosongkan, supaya tabel menunjukkan apa yang masih ada.
 */
export function useBulkDelete(selectedIds: Set<number>, remove: (id: number) => Promise<unknown>, onDone: () => void) {
  const [ids, setIds] = useState<number[]>([]);
  const [open, setOpen] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);

  const onConfirm = async () => {
    setIsDeleting(true);
    try {
      for (const id of ids) await remove(id);
    } catch {
      // Lihat catatan di atas.
    } finally {
      setIsDeleting(false);
      setOpen(false);
      onDone();
    }
  };

  return {
    count: ids.length,
    start: () => {
      setIds([...selectedIds]);
      setOpen(true);
    },
    dialogProps: { open, isDeleting, onConfirm, onCancel: () => !isDeleting && setOpen(false) },
  };
}
