SELECT staged_tracks.medium_id
FROM staged_tracks
LEFT JOIN media ON media.id = staged_tracks.medium_id
WHERE media.id IS NULL
LIMIT 1
