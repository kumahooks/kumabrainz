SELECT id, musicbrainz_id, title, artist_credit_id, date_year, date_month, date_day
FROM releases
WHERE musicbrainz_id = ?
