-- Identitas instalasi ini. Selalu satu baris: satu instalasi untuk satu perusahaan.
CREATE TABLE app_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    app_name VARCHAR(40) NOT NULL DEFAULT 'PPMS',
    company_name VARCHAR(100) NOT NULL DEFAULT '',
    primary_color CHAR(7) NOT NULL DEFAULT '#2563EB',
    logo VARCHAR(255), -- nama objek di penyimpanan
    icon VARCHAR(255),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_by BIGINT REFERENCES users(id)
);

INSERT INTO app_settings DEFAULT VALUES;
