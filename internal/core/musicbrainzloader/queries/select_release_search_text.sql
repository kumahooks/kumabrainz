SELECT recording_releases.recording_id, releases.title
FROM recording_releases
JOIN releases ON releases.id = recording_releases.release_id
WHERE recording_releases.recording_id > ? AND recording_releases.recording_id <= ?
ORDER BY recording_releases.recording_id
