SELECT
    artists.musicbrainz_id,
    artists.name,
    artist_credit_entries.credited_name,
    artist_credit_entries.join_phrase
FROM artist_credit_entries
JOIN artists ON artists.id = artist_credit_entries.artist_id
WHERE artist_credit_entries.artist_credit_id = ?
ORDER BY artist_credit_entries.position
