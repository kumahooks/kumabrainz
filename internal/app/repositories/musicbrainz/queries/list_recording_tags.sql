SELECT tags.name, tags.is_genre
FROM recording_tags
JOIN tags ON tags.id = recording_tags.tag_id
WHERE recording_tags.recording_id = ?
ORDER BY tags.name
