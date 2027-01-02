import { iconSrc, imageSrc, useBranding } from "../hooks/useBranding";

/** Logo perusahaan, atau ikon aplikasi kalau logo belum diunggah. */
export function BrandMark({ className }: { className: string }) {
  const branding = useBranding();
  const src = branding.logo_url ? imageSrc(branding.logo_url) : iconSrc(branding);
  return <img src={src} alt={branding.company_name} className={`w-auto object-contain flex-shrink-0 ${className}`} />;
}
