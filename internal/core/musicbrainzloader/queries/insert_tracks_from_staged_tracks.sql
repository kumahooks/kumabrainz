INSERT INTO tracks (medium_id, position, id, musicbrainz_id, number, title, recording_id)
SELECT medium_id, position, id, musicbrainz_id, number, title, recording_id
FROM staged_tracks
WHERE position > 0 AND is_data_track = 0
