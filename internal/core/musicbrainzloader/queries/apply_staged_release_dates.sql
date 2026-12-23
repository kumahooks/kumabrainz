WITH ranked_release_dates AS (
    SELECT
        release_id,
        date_year,
        date_month,
        date_day,
        ROW_NUMBER() OVER (
            PARTITION BY release_id
            ORDER BY
                date_year IS NULL,
                date_year,
                date_month IS NULL,
                date_month,
                date_day IS NULL,
                date_day
        ) AS row_rank
    FROM staged_release_dates
    WHERE date_year IS NOT NULL OR date_month IS NOT NULL OR date_day IS NOT NULL
)
UPDATE releases
SET
    date_year = ranked_release_dates.date_year,
    date_month = ranked_release_dates.date_month,
    date_day = ranked_release_dates.date_day
FROM ranked_release_dates
WHERE releases.id = ranked_release_dates.release_id
  AND ranked_release_dates.row_rank = 1
