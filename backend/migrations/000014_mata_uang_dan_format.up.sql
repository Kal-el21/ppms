-- Satu mata uang untuk seluruh instalasi. Waktu tetap disimpan dalam UTC;
-- timezone menentukan jam yang ditampilkan dan kapan hari berganti.
ALTER TABLE app_settings
    ADD COLUMN currency CHAR(3) NOT NULL DEFAULT 'IDR',
    ADD COLUMN locale VARCHAR(10) NOT NULL DEFAULT 'id-ID',
    ADD COLUMN timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta';

-- "Hari ini" menurut zona perusahaan. Pakai ini, bukan CURRENT_DATE yang mengikuti UTC.
CREATE FUNCTION company_today() RETURNS DATE LANGUAGE sql STABLE AS
$$ SELECT (now() AT TIME ZONE timezone)::date FROM app_settings $$;
