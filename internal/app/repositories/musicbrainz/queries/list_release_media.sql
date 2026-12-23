SELECT id, position
FROM media
WHERE release_id = ?
ORDER BY position, id
