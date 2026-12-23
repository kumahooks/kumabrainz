SELECT
    tracks.medium_id,
    tracks.musicbrainz_id,
    tracks.position,
    tracks.number,
    tracks.title,
    recordings.musicbrainz_id
FROM media
JOIN tracks ON tracks.medium_id = media.id
JOIN recordings ON recordings.id = tracks.recording_id
WHERE media.release_id = ?
ORDER BY media.position, media.id, tracks.position, tracks.id
