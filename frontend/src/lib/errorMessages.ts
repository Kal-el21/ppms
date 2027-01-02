// Mapping kode error backend ke pesan ramah pengguna dalam Bahasa Indonesia.
// Backend tetap mengirim pesan Inggris (konsisten untuk API contract),
// frontend yang menerjemahkan untuk ditampilkan ke end-user.
export const errorMessageMap: Record<string, string> = {
  INSUFFICIENT_SYSTEM_ROLE: "Anda tidak memiliki izin sistem untuk melakukan aksi ini.",
  INSUFFICIENT_PROJECT_ROLE: "Role Anda di project ini tidak mengizinkan aksi tersebut.",
  NOT_PROJECT_MEMBER: "Anda bukan anggota aktif dari project ini.",
  RESOURCE_NOT_OWNED: "Anda bukan pemilik dari resource ini.",
  PROJECT_LOCKED: "Project ini sedang terkunci untuk perubahan.",
  LAST_PM_PROTECTION: "Ini Project Manager terakhir. Tambahkan Project Manager lain dulu.",
  LAST_ADMIN_PROTECTION: "Ini admin aktif terakhir. Jadikan user lain Admin dulu.",
  INVALID_STATE_TRANSITION: "Aksi ini tidak bisa dilakukan pada status saat ini. Muat ulang halaman untuk melihat status terbaru.",
  NOT_FOUND: "Data yang dicari tidak ditemukan.",
  VALIDATION_ERROR: "Data yang dimasukkan tidak valid.",
  UNAUTHORIZED: "Sesi Anda telah berakhir, silakan login kembali.",
  CONFLICT: "Data sudah diubah orang lain. Tutup lalu buka lagi form ini, atau refresh halaman.",
  RATE_LIMITED: "Terlalu banyak percobaan, silakan coba lagi sebentar.",
  FILE_TOO_LARGE: "Ukuran file melebihi batas maksimal 25MB.",
  UNSUPPORTED_FILE_TYPE: "Jenis file tidak didukung.",
  DUPLICATE_ENTRY: "Data ini sudah pernah dikirim sebelumnya.",
  PASSWORD_CHANGE_REQUIRED: "Ganti password awal Anda dulu sebelum melanjutkan.",
  CSRF_INVALID: "Permintaan ditolak karena token keamanan tidak cocok, silakan muat ulang halaman.",
  INTERNAL_ERROR: "Terjadi kesalahan pada server, silakan coba lagi.",
};

export interface FieldError {
  field: string;
  rule: string;
  param?: string;
}

const fieldLabels: Record<string, string> = {
  name: "Nama",
  title: "Judul",
  full_name: "Nama lengkap",
  email: "Email",
  password: "Password",
  new_password: "Password baru",
  old_password: "Password lama",
  otp_code: "Kode OTP",
  description: "Deskripsi",
  business_goal: "Tujuan bisnis",
  expected_outcome: "Hasil yang diharapkan",
  category: "Kategori",
  notes: "Catatan",
  comment: "Komentar",
  reason: "Alasan",
  revision_reason: "Alasan revisi",
  priority: "Prioritas",
  initiation_type: "Jenis inisiasi",
  status: "Status",
  type: "Jenis",
  amount: "Jumlah",
  allocated_budget: "Alokasi budget",
  estimated_budget: "Estimasi anggaran",
  budget_name: "Nama budget",
  budget_type: "Jenis budget",
  capex_ceiling: "Pagu CAPEX",
  opex_ceiling: "Pagu OPEX",
  year: "Tahun",
  level_order: "Urutan level",
  role_required: "Role",
  progress: "Progress",
  user_id: "User",
  budget: "Budget",
  user_ids: "Assignee",
  milestone_id: "Milestone",
  app_name: "Nama aplikasi",
  company_name: "Nama perusahaan",
  primary_color: "Warna utama",
  currency: "Mata uang",
  locale: "Format angka dan tanggal",
  language: "Bahasa",
  timezone: "Zona waktu",
};

const ruleMessages: Record<string, (param: string) => string> = {
  required: () => "wajib diisi",
  nonzero: () => "wajib diisi dan tidak boleh 0",
  min_length: (p) => `minimal ${p} karakter`,
  max_length: (p) => `maksimal ${p} karakter`,
  len: (p) => `harus ${p} karakter`,
  min: (p) => `minimal ${p}`,
  max: (p) => `maksimal ${p}`,
  gte: (p) => `minimal ${p}`,
  gt: (p) => `harus lebih dari ${p}`,
  unique: () => "sudah terdaftar",
  viewer_role: () => "memakai akun Viewer, jadi hanya bisa menjadi Observer",
  email: () => "bukan alamat email yang benar",
  hexcolor: () => "harus berupa kode warna seperti #2563EB",
  mismatch: (p) => `di file berbeda dengan pengaturan aplikasi (${p}). Angkanya tidak dikonversi, jadi file ini tidak bisa diimpor`,
  locked: () => "tidak bisa diganti karena sudah ada data biaya",
  contrast: () => "terlalu terang, jadi teks putih di tombol sulit dibaca. Pilih warna yang lebih gelap",
};

function describeField({ field, rule, param = "" }: FieldError): string {
  return `${fieldLabels[field] ?? field} ${ruleMessages[rule]?.(param) ?? "tidak valid"}.`;
}

export function getErrorMessage(code?: string, fallback?: string, fields?: FieldError[]): string {
  if (fields?.length) {
    return fields.map(describeField).join(" ");
  }
  if (code && errorMessageMap[code]) {
    return errorMessageMap[code];
  }
  return fallback || "Terjadi kesalahan yang tidak diketahui.";
}