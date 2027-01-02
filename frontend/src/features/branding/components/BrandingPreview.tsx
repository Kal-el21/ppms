import type { Branding } from "../api/brandingApi";
import { documentTitle, iconSrc, imageSrc } from "../hooks/useBranding";

/** Tiruan tab browser dan halaman login dengan identitas yang belum disimpan. */
export function BrandingPreview({ branding }: { branding: Branding }) {
  return (
    <div className="rounded-lg border border-border overflow-hidden" aria-label="Pratinjau">
      <div className="bg-surface-tertiary px-3 pt-2">
        <div className="inline-flex max-w-full items-center gap-2 rounded-t-md bg-surface px-3 py-1.5">
          <img src={iconSrc(branding)} alt="" className="h-4 w-4 object-contain flex-shrink-0" />
          <span className="text-[12px] text-ink-primary truncate">{documentTitle(branding)}</span>
        </div>
      </div>
      <div className="p-5" style={{ background: `color-mix(in oklab, ${branding.primary_color} 85%, black)` }}>
        <div className="flex items-center gap-2.5">
          <span className="bg-white rounded-md p-1.5 flex-shrink-0">
            <img src={branding.logo_url ? imageSrc(branding.logo_url) : iconSrc(branding)} alt="" className="h-7 max-w-[130px] object-contain" />
          </span>
          <span className="min-w-0 break-words text-white font-semibold text-[15px] tracking-tight">{branding.app_name}</span>
        </div>
        <p className="mt-10 text-[12px] text-white/75 break-words">
          © {new Date().getFullYear()} {branding.company_name || branding.app_name}
        </p>
      </div>
      <div className="bg-surface p-5">
        <div className="rounded-md px-3.5 py-2 text-center text-[13px] font-medium text-white" style={{ background: branding.primary_color }}>
          Masuk
        </div>
      </div>
    </div>
  );
}
