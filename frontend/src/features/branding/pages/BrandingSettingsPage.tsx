import { useState, type FormEvent } from "react";
import { PageHeader } from "@/components/shared/PageHeader";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { BrandingSettings } from "../api/brandingApi";
import { BrandingImageField } from "../components/BrandingImageField";
import { BrandingPreview } from "../components/BrandingPreview";
import { RegionalSettingsCard } from "../components/RegionalSettingsCard";
import { DEFAULT_COLOR, useBranding } from "../hooks/useBranding";
import { useUpdateBranding } from "../hooks/useBrandingSettings";

export default function BrandingSettingsPage() {
  const branding = useBranding();
  const { mutate: update, isPending } = useUpdateBranding();
  // Hanya isian yang diubah; sisanya mengikuti data terbaru dari server.
  const [changes, setChanges] = useState<Partial<BrandingSettings>>({});

  const form = { ...branding, ...changes };
  const colorValid = /^#[0-9a-f]{6}$/i.test(form.primary_color);
  const shownColor = colorValid ? form.primary_color : branding.primary_color;

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    update(changes, { onSuccess: () => setChanges({}) });
  };

  return (
    <div className="max-w-4xl">
      <PageHeader title="Pengaturan Aplikasi" subtitle="Nama, logo, warna, mata uang, dan zona waktu yang berlaku untuk semua pengguna." />

      <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px] items-start">
        <div className="space-y-5 min-w-0">
          <Card>
            <CardHeader><CardTitle>Nama dan warna</CardTitle></CardHeader>
            <CardContent>
              <form onSubmit={handleSubmit} className="space-y-4">
                <div>
                  <Label htmlFor="app_name">Nama aplikasi</Label>
                  <Input id="app_name" required maxLength={40} value={form.app_name} onChange={(e) => setChanges({ ...changes, app_name: e.target.value })} />
                </div>
                <div>
                  <Label htmlFor="company_name">Nama perusahaan</Label>
                  <Input id="company_name" maxLength={100} value={form.company_name} onChange={(e) => setChanges({ ...changes, company_name: e.target.value })} />
                  <p className="text-[12px] text-ink-secondary mt-1.5">Boleh dikosongkan.</p>
                </div>
                <div>
                  <Label htmlFor="primary_color">Warna utama</Label>
                  <div className="flex flex-wrap items-center gap-2">
                    <input
                      type="color"
                      aria-label="Pilih warna utama"
                      value={shownColor.toLowerCase()}
                      onChange={(e) => setChanges({ ...changes, primary_color: e.target.value.toUpperCase() })}
                      className="h-9 w-12 flex-shrink-0 cursor-pointer rounded-md border border-border-strong bg-surface p-1 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                    />
                    <Input
                      id="primary_color"
                      required
                      maxLength={7}
                      value={form.primary_color}
                      aria-invalid={!colorValid}
                      aria-describedby="primary_color_hint"
                      onChange={(e) => setChanges({ ...changes, primary_color: e.target.value.trim() })}
                      className="w-32"
                    />
                    {form.primary_color.toUpperCase() !== DEFAULT_COLOR && (
                      <Button type="button" variant="ghost" size="sm" onClick={() => setChanges({ ...changes, primary_color: DEFAULT_COLOR })}>
                        Pakai warna bawaan
                      </Button>
                    )}
                  </div>
                  <p id="primary_color_hint" className={`text-[12px] mt-1.5 ${colorValid ? "text-ink-secondary" : "text-danger-600"}`}>
                    {colorValid ? "Dipakai di tombol, menu, dan grafik. Warna yang terlalu terang akan ditolak." : "Isi dengan kode warna seperti #2563EB."}
                  </p>
                </div>
                <div className="flex gap-2">
                  <Button type="submit" variant="primary" disabled={isPending || !colorValid || Object.keys(changes).length === 0}>
                    {isPending ? "Menyimpan..." : "Simpan perubahan"}
                  </Button>
                  {Object.keys(changes).length > 0 && (
                    <Button type="button" variant="ghost" onClick={() => setChanges({})} disabled={isPending}>Batalkan</Button>
                  )}
                </div>
              </form>
            </CardContent>
          </Card>

          <Card>
            <CardHeader><CardTitle>Logo dan ikon</CardTitle></CardHeader>
            <CardContent className="space-y-5">
              <p className="text-[13px] text-ink-secondary">Gambar langsung dipakai setelah diunggah. PNG, JPG, atau WebP, maksimal 2MB.</p>
              <BrandingImageField kind="logo" hint="Tampil di sidebar dan halaman login. Boleh memanjang." />
              <BrandingImageField kind="icon" hint="Tampil di tab browser dan sidebar yang diciutkan. Sebaiknya persegi." />
            </CardContent>
          </Card>

          <RegionalSettingsCard />
        </div>

        <section className="lg:sticky lg:top-6">
          <h2 className="text-[13px] font-medium text-ink-secondary mb-2">Pratinjau</h2>
          <BrandingPreview branding={{ ...form, primary_color: shownColor }} />
        </section>
      </div>
    </div>
  );
}
