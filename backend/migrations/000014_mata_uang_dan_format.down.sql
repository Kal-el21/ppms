DROP FUNCTION company_today();

ALTER TABLE app_settings
    DROP COLUMN currency,
    DROP COLUMN locale,
    DROP COLUMN timezone;
