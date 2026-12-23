CREATE VIRTUAL TABLE recording_search USING fts5 (
    title,
    artist,
    release,
    content = '',
    tokenize = 'unicode61 remove_diacritics 2'
);
