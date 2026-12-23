INSERT OR IGNORE INTO recording_releases (recording_id, release_id)
SELECT staged_tracks.recording_id, media.release_id
FROM staged_tracks
JOIN media ON media.id = staged_tracks.medium_id
