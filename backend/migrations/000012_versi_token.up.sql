-- Versi token dinaikkan saat password diganti atau semua perangkat dikeluarkan,
-- sehingga access token lama langsung ditolak.
ALTER TABLE users ADD COLUMN token_version INT NOT NULL DEFAULT 0;
