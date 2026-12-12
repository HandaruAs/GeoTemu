ALTER TABLE areas
    DROP CONSTRAINT IF EXISTS chk_areas_volcano,
    DROP COLUMN IF EXISTS volcano_name,
    DROP COLUMN IF EXISTS volcano_code;