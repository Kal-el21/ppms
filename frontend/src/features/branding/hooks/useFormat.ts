import { useMemo } from "react";
import type { Branding } from "../api/brandingApi";
import { useBranding } from "./useBranding";

type Value = string | null | undefined;

export function createFormat({ currency, locale, timezone }: Pick<Branding, "currency" | "locale" | "timezone">) {
  const show = (formatter: Intl.DateTimeFormat) => (value: Value) => (value ? formatter.format(new Date(value)) : "—");

  // Rupiah tidak memakai sen. Database menyimpan dua angka desimal, jadi mata uang lain dibatasi dua.
  const standard = new Intl.NumberFormat(locale, { style: "currency", currency }).resolvedOptions().maximumFractionDigits ?? 2;
  const digits = currency === "IDR" ? 0 : Math.min(2, standard);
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
