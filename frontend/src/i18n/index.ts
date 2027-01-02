import { useLayoutEffect } from "react";
import { useAuth } from "@/features/auth/context/AuthContext";
import { useBranding } from "@/features/branding/hooks/useBranding";
import type { Language } from "@/types";
import en from "./en";
import id, { type Texts } from "./id";

const texts: Record<Language, Texts> = { id, en };

/** Pilihan user, atau bahasa perusahaan kalau belum memilih atau belum login. */
export function useLanguage(): Language {
  const { user } = useAuth();
  const { language } = useBranding();
  return user?.language ?? language;
}

/** Teks tampilan dalam bahasa yang sedang dipakai. */
export function useTexts(): Texts {
  return texts[useLanguage()];
}

/** Memberi tahu browser dan pembaca layar bahasa halaman ini. Dipanggil sekali di akar aplikasi. */
export function useApplyLanguage() {
  const language = useLanguage();
  useLayoutEffect(() => {
    document.documentElement.lang = language;
  }, [language]);
}
