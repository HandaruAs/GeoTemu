ALTER TABLE road_reports
    ADD COLUMN reporter_lat DOUBLE PRECISION,
    ADD COLUMN reporter_lng DOUBLE PRECISION,
    ADD COLUMN reporter_accuracy_m DOUBLE PRECISION,
    ADD CONSTRAINT chk_road_reports_reporter_location CHECK (
        (reporter_lat IS NULL AND reporter_lng IS NULL)
        OR (
            reporter_lat IS NOT NULL AND reporter_lng IS NOT NULL
            AND reporter_lat BETWEEN -90 AND 90
            AND reporter_lng BETWEEN -180 AND 180
        )
    ),
    ADD CONSTRAINT chk_road_reports_reporter_accuracy CHECK (
        reporter_accuracy_m IS NULL OR reporter_accuracy_m >= 0
    );
