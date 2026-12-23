INSERT INTO release_labels (release_id, position, label_id)
SELECT
    release_id,
    ROW_NUMBER() OVER (PARTITION BY release_id ORDER BY source_id) - 1,
    label_id
FROM staged_release_labels
