SELECT
    labels.musicbrainz_id,
    labels.name
FROM release_labels
LEFT JOIN labels ON labels.id = release_labels.label_id
WHERE release_labels.release_id = ?
ORDER BY release_labels.position
