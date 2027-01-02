import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useTexts } from "@/i18n";
import { Button } from "@/components/ui/button";

interface ConfirmDeleteDialogProps {
  open: boolean;
  title?: string;
  description?: string;
  itemName?: string;
  onConfirm: () => void;
  onCancel: () => void;
  isDeleting?: boolean;
  confirmLabel?: string;
}

export function ConfirmDeleteDialog({
  open,
  title,
  description,
  itemName,
  onConfirm,
  onCancel,
  isDeleting = false,
  confirmLabel,
}: ConfirmDeleteDialogProps) {
  const t = useTexts();
  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && onCancel()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title ?? t.confirmDelete.title}</DialogTitle>
          <DialogDescription>
            {description ||
              (itemName ? t.confirmDelete.item(itemName) : t.confirmDelete.selected)}
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={onCancel} disabled={isDeleting}>
            {t.common.cancel}
          </Button>
          <Button variant="danger" onClick={onConfirm} disabled={isDeleting}>
            {isDeleting ? (confirmLabel ? t.common.saving : t.common.deleting) : (confirmLabel ?? t.common.delete)}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
