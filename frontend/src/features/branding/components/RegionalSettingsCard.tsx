import { useMemo, useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Select } from "@/components/ui/select";
import { useLanguage } from "@/i18n";
import type { BrandingSettings } from "../api/brandingApi";
import { useBranding } from "../hooks/useBranding";
import { useCurrencyLocked, useUpdateBranding } from "../hooks/useBrandingSettings";
import { createFormat } from "../hooks/useFormat";

// Mata uang yang masih berlaku dan diterima backend. Daftar dari browser tidak dipakai karena memuat mata uang lama.
const CURRENCIES =
  "AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BGN BHD BIF BMD BND BOB BRL BSD BTN BWP BYN BZD CAD CDF CHF CLP CNY COP CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD UYU UZS VES VND VUV WST XAF XCD XCG XOF XPF YER ZAR ZMW ZWG".split(" ");

const LOCALES = [
  { value: "id-ID", label: "Indonesia" },
  { value: "en-GB", label: "Inggris (Britania)" },
  { value: "en-US", label: "Inggris (Amerika)" },
];

const currencyNames = new Intl.DisplayNames("id-ID", { type: "currency" });
const currencyOption = (code: string) => ({ value: code, label: `${code} (${currencyNames.of(code)})` });
const timezoneOption = (name: string) => ({ value: name, label: name.replaceAll("_", " ") });

const browserTimezone = Intl.DateTimeFormat().resolvedOptions().timeZone;

export function RegionalSettingsCard() {
  const branding = useBranding();
  const currencyLocked = useCurrencyLocked();
  const { mutate: update, isPending } = useUpdateBranding();
  // Hanya isian yang diubah; sisanya mengikuti data terbaru dari server.
  const language = useLanguage();
  const [edits, setChanges] = useState<Partial<BrandingSettings>>({});
  // Pilihan mata uang dibuang kalau ternyata sudah terkunci, supaya isian lain tetap bisa disimpan.
  const { currency: newCurrency, ...otherEdits } = edits;
  const changes: Partial<BrandingSettings> = newCurrency && !currencyLocked ? edits : otherEdits;
  const [now] = useState(() => new Date().toISOString());

  const { currency, locale, timezone } = { ...branding, ...changes };
  const example = useMemo(() => createFormat({ currency, locale, timezone, language }), [currency, locale, timezone, language]);

  // Nilai tersimpan selalu ikut, walaupun browser ini tidak mengenalnya.
  const timezones = useMemo(
    () => [...new Set([...Intl.supportedValuesOf("timeZone"), "UTC", branding.timezone])].sort().map(timezoneOption),
    [branding.timezone]
  );
  const currencies = useMemo(() => [...new Set([...CURRENCIES, branding.currency])].sort().map(currencyOption), [branding.currency]);

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    update(changes, { onSuccess: () => setChanges({}) });
  };

  return (
    <Card>
      <CardHeader><CardTitle>Mata uang, format, dan zona waktu</CardTitle></CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <Label htmlFor="currency">Mata uang</Label>
            <Select
              id="currency"
              options={currencies}
              value={currency}
              disabled={currencyLocked !== false}
              aria-describedby="currency_hint"
              onChange={(e) => setChanges({ ...changes, currency: e.target.value })}
            />
            <p id="currency_hint" className="text-[12px] text-ink-secondary mt-1.5">
              {currencyLocked
                ? "Terkunci karena sudah ada data biaya. Angka lama tidak dikonversi, jadi artinya akan berubah kalau mata uangnya diganti."
                : "Pilih sebelum mengisi budget. Setelah ada data biaya, mata uang tidak bisa diganti."}
            </p>
          </div>
          <div>
            <Label htmlFor="locale">Format angka dan tanggal</Label>
            <Select id="locale" options={LOCALES} value={locale} onChange={(e) => setChanges({ ...changes, locale: e.target.value })} />
          </div>
          <div>
            <Label htmlFor="timezone">Zona waktu perusahaan</Label>
            <Select
              id="timezone"
              options={timezones}
              value={timezone}
              aria-describedby="timezone_hint"
              onChange={(e) => setChanges({ ...changes, timezone: e.target.value })}
            />
            <p id="timezone_hint" className="text-[12px] text-ink-secondary mt-1.5">
              Menentukan jam yang tampil dan kapan tenggat dianggap lewat, untuk semua pengguna.
            </p>
            {browserTimezone && browserTimezone !== timezone && (
              <div className="flex flex-wrap items-center gap-x-2 text-[12px] text-ink-secondary mt-1.5">
                <span>Browser Anda memakai {timezoneOption(browserTimezone).label}.</span>
                <Button type="button" variant="ghost" size="sm" onClick={() => setChanges({ ...changes, timezone: browserTimezone })}>
                  Pakai zona ini
                </Button>
              </div>
            )}
          </div>
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 rounded-md bg-surface-secondary p-3 text-[13px]">
            <dt className="text-ink-secondary">Contoh uang</dt>
            <dd className="text-ink-primary">{example.money(1234567.5)}</dd>
            <dt className="text-ink-secondary">Waktu sekarang</dt>
            <dd className="text-ink-primary">{example.dateTime(now)}</dd>
          </dl>
          <div className="flex gap-2">
            <Button type="submit" variant="primary" disabled={isPending || Object.keys(changes).length === 0}>
              {isPending ? "Menyimpan..." : "Simpan perubahan"}
            </Button>
            {Object.keys(changes).length > 0 && (
              <Button type="button" variant="ghost" onClick={() => setChanges({})} disabled={isPending}>Batalkan</Button>
            )}
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
