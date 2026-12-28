-- Admin bawaan yang password-nya belum pernah diganti wajib menggantinya
-- sebelum bisa memakai endpoint lain.
ALTER TABLE users ADD COLUMN must_change_password BOOLEAN NOT NULL DEFAULT false;

UPDATE users SET must_change_password = true
WHERE email = 'admin@ppms.local' AND password_hash = '$2a$12$B9Ukxq8z3QYxVTDhKksiwuLZkCblkvv5V1ovQspt6.MgQUQv5MQhC';
