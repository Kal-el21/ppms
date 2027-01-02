import type { AxiosError } from "axios";
import { currentTexts } from "@/i18n/texts";

interface FieldError {
  field: string;
  rule: string;
  param?: string;
}

export type ApiErrorBody = { code?: string; fields?: FieldError[] } | null;

/**
 * Kalimat untuk pengguna dalam bahasa yang sedang dipakai. Pesan dari backend berbahasa Inggris untuk
 * pengembang, jadi tidak pernah ditampilkan; yang dipakai hanya kode dan daftar isiannya.
 */
export function getErrorMessage(error: AxiosError<ApiErrorBody>): string {
  const t = currentTexts().errors;
  if (!error.response) return t.serverUnreachable;

  const { code = "", fields } = error.response.data ?? {};
  // Di kedua endpoint ini UNAUTHORIZED berarti isiannya ditolak, bukan sesi yang berakhir.
  if (code === "UNAUTHORIZED" && error.config?.url?.includes("/auth/login")) return t.loginRejected;
  if (code === "UNAUTHORIZED" && error.config?.url?.includes("-otp")) return t.otpRejected;

  if (fields?.length) {
    const labels: Record<string, string> = t.fields;
    const rules: Record<string, (param: string) => string> = t.rules;
    return fields.map(({ field, rule, param = "" }) => `${labels[field] ?? field} ${(rules[rule] ?? rules.invalid)(param)}.`).join(" ");
  }
  return (t.codes as Record<string, string>)[code] ?? t.unknown;
}
