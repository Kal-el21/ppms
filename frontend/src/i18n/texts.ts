import type { Language } from "@/types";
import en from "./en";
import id, { type Texts } from "./id";

export const texts: Record<Language, Texts> = { id, en };

/** Untuk kode di luar komponen React. Bahasanya dipasang useApplyLanguage; di komponen pakai useTexts. */
export const currentTexts = (): Texts => texts[document.documentElement.lang as Language] ?? id;
