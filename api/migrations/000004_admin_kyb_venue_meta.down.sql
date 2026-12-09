ALTER TABLE owner_legalities
    DROP COLUMN IF EXISTS venue_address,
    DROP COLUMN IF EXISTS kota_kode,
    DROP COLUMN IF EXISTS venue_name;
