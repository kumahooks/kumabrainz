SELECT tags.name, tags.is_genre
FROM release_tags
JOIN tags ON tags.id = release_tags.tag_id
WHERE release_tags.release_id = ?
ORDER BY tags.name
