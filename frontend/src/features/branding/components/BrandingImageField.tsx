import { useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { ConfirmDeleteDialog } from "@/components/shared/ConfirmDeleteDialog";
import type { BrandingImage } from "../api/brandingApi";
import { iconSrc, imageSrc, useBranding } from "../hooks/useBranding";
import { imageLabels, useDeleteBrandingImage, useUploadBrandingImage } from "../hooks/useBrandingSettings";

export function BrandingImageField({ kind, hint }: { kind: BrandingImage; hint: string }) {
  const branding = useBranding();
  const inputRef = useRef<HTMLInputElement>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const upload = useUploadBrandingImage(kind);
  const remove = useDeleteBrandingImage(kind);

  const label = imageLabels[kind];
  const url = kind === "logo" ? branding.logo_url : branding.icon_url;

  return (
    <div className="flex items-center gap-4">
      <div className="h-16 w-28 flex-shrink-0 rounded-md border border-border bg-white p-2 flex items-center justify-center">
        {kind === "logo" && !url ? (
          // Kotaknya selalu putih, jadi warna teksnya tidak mengikuti tema.
          <span className="text-[12px] text-slate-500">Belum ada</span>
        ) : (
          <img src={url ? imageSrc(url) : iconSrc(branding)} alt={`${label} saat ini`} className="max-h-full max-w-full object-contain" />
        )}
      </div>
      <div className="min-w-0">
        <p className="text-[13px] font-medium text-ink-primary">{label}</p>
        <p className="text-[12px] text-ink-secondary mt-0.5 mb-2">{hint}</p>
        <input
          ref={inputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          className="hidden"
          onChange={(e) => {
            const input = e.target;
            const file = input.files?.[0];
            if (file) upload.mutate(file, { onSettled: () => { input.value = ""; } });
          }}
        />
        <div className="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            aria-label={`${url ? "Ganti" : "Unggah"} ${label.toLowerCase()}`}
            onClick={() => inputRef.current?.click()}
            disabled={upload.isPending || remove.isPending}
          >
            {upload.isPending ? "Mengunggah..." : url ? "Ganti" : "Unggah"}
          </Button>
          {url && (
            <Button
              variant="ghost"
              size="sm"
              aria-label={`Hapus ${label.toLowerCase()}`}
              onClick={() => setConfirmOpen(true)}
              disabled={upload.isPending || remove.isPending}
            >
              Hapus
            </Button>
          )}
        </div>
      </div>

      <ConfirmDeleteDialog
        open={confirmOpen}
        title={`Hapus ${label.toLowerCase()}?`}
        description="Gambar bawaan akan dipakai lagi. Untuk mengembalikannya, Anda perlu mengunggah berkasnya lagi."
        isDeleting={remove.isPending}
        onConfirm={() => remove.mutate(undefined, { onSettled: () => setConfirmOpen(false) })}
        onCancel={() => setConfirmOpen(false)}
      />
    </div>
  );
}
