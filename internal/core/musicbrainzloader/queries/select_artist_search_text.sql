SELECT recordings.id, artist_credit_entries.credited_name, artists.name
FROM recordings
JOIN artist_credit_entries
  ON artist_credit_entries.artist_credit_id = recordings.artist_credit_id
JOIN artists ON artists.id = artist_credit_entries.artist_id
WHERE recordings.id > ? AND recordings.id <= ?
ORDER BY recordings.id, artist_credit_entries.position
