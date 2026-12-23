SELECT
    recordings.id,
    recordings.musicbrainz_id,
    recordings.title,
    recordings.artist_credit_id,
    bm25(recording_search) AS bm25_score
FROM recording_search
JOIN recordings ON recordings.id = recording_search.rowid
WHERE recording_search MATCH ?
ORDER BY bm25_score, recordings.id
LIMIT ?
