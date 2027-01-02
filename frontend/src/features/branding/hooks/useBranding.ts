import { useLayoutEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import axiosInstance from "@/api/axiosInstance";
import { brandingApi, type Branding } from "../api/brandingApi";

const STORAGE_KEY = "ppms-branding";
export const DEFAULT_COLOR = "#2563EB";
const DEFAULT_BRANDING: Branding = {
  app_name: "PPMS",
  company_name: "",
  primary_color: DEFAULT_COLOR,
  currency: "IDR",
  locale: "id-ID",
  timezone: "Asia/Jakarta",
  language: "id",
};

// Identitas terakhir disimpan di browser supaya nama dan warna bawaan tidak sempat terlihat saat halaman dimuat.
function readStored(): Branding {
  try {
    return { ...DEFAULT_BRANDING, ...JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "{}") };
  } catch {
    return DEFAULT_BRANDING;
  }
}

export function useBranding(): Branding {
  const { data } = useQuery({
    queryKey: ["branding"],
    queryFn: brandingApi.get,
    initialData: readStored,
    initialDataUpdatedAt: 0,
  });
  return data;
}

export const imageSrc = (url: string) => `${axiosInstance.defaults.baseURL}${url}`;

export const documentTitle = ({ app_name, company_name }: Branding) => [app_name, company_name].filter(Boolean).join(" — ");

/** Ikon yang diunggah admin, atau huruf pertama nama aplikasi di atas warna utama. */
export function iconSrc({ icon_url, app_name, primary_color }: Branding) {
  if (icon_url) return imageSrc(icon_url);
  const letter = ([...app_name.trim()][0] ?? "").toUpperCase().replace(/[<&]/g, "");
  return `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="6" fill="${primary_color}"/><text x="16" y="22" text-anchor="middle" fill="white" font-family="system-ui, sans-serif" font-size="18" font-weight="700">${letter}</text></svg>`
  )}`;
}

/** Memasang judul tab, ikon tab, dan warna utama. Dipanggil sekali di akar aplikasi. */
export function useApplyBranding() {
  const branding = useBranding();

  useLayoutEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(branding));
    document.title = documentTitle(branding);

    const link = document.querySelector<HTMLLinkElement>("link[rel=icon]");
    if (link) {
      link.removeAttribute("type");
      link.href = iconSrc(branding);
    }

    // Warna bawaan memakai daftar warna di index.css; warna lain turunannya dihitung di sana.
    const root = document.documentElement;
    root.toggleAttribute("data-brand", branding.primary_color.toUpperCase() !== DEFAULT_COLOR);
    root.style.setProperty("--brand", branding.primary_color);
  }, [branding]);
}
