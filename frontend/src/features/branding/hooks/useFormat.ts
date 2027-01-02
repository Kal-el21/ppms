import { useMemo } from "react";
import type { Branding } from "../api/brandingApi";
import { useBranding } from "./useBranding";

type Value = string | null | undefined;

// Mata uang tanpa pecahan menurut ISO 4217, ditambah rupiah yang sennya tidak dipakai. Data browser tidak dipakai
// karena berbeda antarversi. Samakan dengan currenciesWithoutCents di backend (reporting/service/money.go).
const CURRENCIES_WITHOUT_CENTS = "IDR BIF CLP DJF GNF ISK JPY KMF KRW PYG RWF UGX VND VUV XAF XOF XPF".split(" ");

// Browser lama bisa belum mengenal zona yang baru dibuat. UTC dipakai supaya halaman tetap terbuka.
function knownTimezone(timezone: string) {
  try {
    new Intl.DateTimeFormat("en", { timeZone: timezone });
    return timezone;
  } catch {
    return "UTC";
  }
}

export function createFormat({ currency, locale, timezone: companyTimezone }: Pick<Branding, "currency" | "locale" | "timezone">) {
  const show = (formatter: Intl.DateTimeFormat) => (value: Value) => (value ? formatter.format(new Date(value)) : "—");

  const timezone = knownTimezone(companyTimezone);

  // Database menyimpan dua angka desimal, jadi mata uang lain dibatasi dua.
  const digits = CURRENCIES_WITHOUT_CENTS.includes(currency) ? 0 : 2;
  const money = new Intl.NumberFormat(locale, { style: "currency", currency, minimumFractionDigits: digits, maximumFractionDigits: digits });

  return {
    currency,
    /** Nilai `step` untuk input uang. */
    moneyStep: 10 ** -digits,
    money: (value: number | null | undefined) => money.format(value ?? 0),
    /** Untuk tanggal tanpa jam. Nilainya tengah malam UTC, jadi tidak boleh digeser ke zona mana pun. */
    date: show(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: "UTC" })),
    dateTime: show(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short", timeZone: timezone })),
    dateTimeWithSeconds: show(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "medium", timeZone: timezone })),
    /** Tanggal dari sebuah waktu, menurut zona perusahaan. */
    dayOf: show(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: timezone })),
  };
}

/** Format uang, tanggal, dan jam menurut pengaturan perusahaan. Jangan memakai toLocaleString langsung. */
export function useFormat() {
  const { currency, locale, timezone } = useBranding();
  return useMemo(() => createFormat({ currency, locale, timezone }), [currency, locale, timezone]);
}
