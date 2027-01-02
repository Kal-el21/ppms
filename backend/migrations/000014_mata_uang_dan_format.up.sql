-- Satu mata uang untuk seluruh instalasi. Waktu tetap disimpan dalam UTC;
-- timezone menentukan jam yang ditampilkan dan kapan hari berganti.
ALTER TABLE app_settings
    ADD COLUMN currency CHAR(3) NOT NULL DEFAULT 'IDR',
    ADD COLUMN locale VARCHAR(10) NOT NULL DEFAULT 'id-ID',
    ADD COLUMN timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta';
