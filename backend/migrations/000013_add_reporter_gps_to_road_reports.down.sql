ALTER TABLE road_reports
    DROP CONSTRAINT chk_road_reports_reporter_location,
    DROP CONSTRAINT chk_road_reports_reporter_accuracy,
    DROP COLUMN reporter_lat,
    DROP COLUMN reporter_lng,
    DROP COLUMN reporter_accuracy_m;
