-- Bahasa teks aplikasi, terpisah dari locale (format angka dan tanggal).
ALTER TABLE app_settings ADD COLUMN language VARCHAR(5) NOT NULL DEFAULT 'id';

-- NULL berarti mengikuti bahasa perusahaan.
ALTER TABLE users ADD COLUMN language VARCHAR(5);
