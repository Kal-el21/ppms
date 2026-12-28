import SecuritySettings from "@/features/settings/components/SecuritySettings";

// Halaman tanpa layout dashboard: selama wajib ganti password, endpoint lain ditolak backend.
export default function GantiPasswordPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-surface-secondary p-4">
      <div className="w-full max-w-lg space-y-4">
        <div>
          <h1 className="text-[18px] font-semibold m-0">Ganti password</h1>
          <p className="text-[13px] text-ink-secondary mt-1 m-0">
            Akun ini masih memakai password awal. Ganti password dulu sebelum melanjutkan, lalu login lagi dengan
            password baru.
          </p>
        </div>
        <SecuritySettings />
      </div>
    </div>
  );
}
