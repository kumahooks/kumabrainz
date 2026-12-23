SELECT
    releases.musicbrainz_id,
    releases.title,
    release_statuses.name,
    releases.date_year,
    releases.date_month,
    releases.date_day
FROM recording_releases
JOIN releases ON releases.id = recording_releases.release_id
LEFT JOIN release_statuses ON release_statuses.id = releases.status_id
WHERE recording_releases.recording_id = ?
ORDER BY
    releases.date_year IS NULL,
    releases.date_year,
    releases.date_month IS NULL,
    releases.date_month,
    releases.date_day IS NULL,
    releases.date_day,
    releases.title,
    releases.id
