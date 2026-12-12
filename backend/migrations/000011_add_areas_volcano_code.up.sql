-- Pemetaan area -> gunung api MAGMA. Memakai kode gunung tetap (bukan jarak):
-- radius akan menjadi tafsiran kita tentang "relevan", sedangkan data MAGMA
-- harus ditampilkan apa adanya. Area baru cukup diisi kolom ini lalu server di-restart.
ALTER TABLE areas
    ADD COLUMN volcano_code VARCHAR(10),
    ADD COLUMN volcano_name VARCHAR(100),
    ADD CONSTRAINT chk_areas_volcano CHECK ((volcano_code IS NULL) = (volcano_name IS NULL));

-- volcano_name = nama gunung persis seperti di daftar tingkat aktivitas MAGMA.
UPDATE areas SET volcano_code = 'RAU', volcano_name = 'Raung'  WHERE slug = 'raung';
UPDATE areas SET volcano_code = 'SMR', volcano_name = 'Semeru' WHERE slug = 'semeru';