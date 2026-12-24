kumabrainz
============

This is a personal mirror of MusicBrainz dataset, made to be used in my personal music player [wired](https://github.com/kumahooks/wired).

Basically, from some dataset MusicBrainz kindly offers us to download, we convert it into a SQLite database and serve it from a subset of MusicBrainz's API over HTTP.

dataset
============

Dumps come from [here](https://data.metabrainz.org/pub/musicbrainz/data/fullexport/). I built the SQLite tool around the `mbdump.tar.bz2` (has the artists, recordings, releases,t racks, labels, and artist credits) and `mbdump-derived.tar.bz2` (tags and genres).

what is processed
============

My usecase does not require absolutely everything MusicBrainz has to offer, which brings down our database to only 18 GB. The server can be comfortably ran very well under 100 MB of memory, provided you have the 18 GB of disk space. Having said that, I store the following values:
- Recording search by recording title, artist, and release title.
- Recording lookup with title, artist credits, releases, genres, and tags.
- Release lookup with title, date, artist credits, labels, media, tracks, genres, and tags.

building the database
============

```sh
go run ./cmd/build \
  -core ./mbdump.tar.bz2 \
  -derived ./mbdump-derived.tar.bz2 \
  -out ./dist/kumabrainz.db
```

running
============

The server reads configuration from environment variables (or defaults), resolving relative paths against the binary directory. The env vars are:

- `SERVER_HOST` (default `0.0.0.0`)
- `SERVER_PORT` (default `20500`)
- `SERVER_DB_DRIVER` (default `sqlite`)
- `SERVER_DB_PATH` (default `./kumabrainz.db`)
- `SERVER_AUTH_TOKEN_FILE` (default `token`)
- `SERVER_LOG_DIR` (default `./data/logs`)

auth
============

I made a very simple auth just because, but overall it doesn't matter much as the server is read-only. Too lazy to make a proper auth system, the current auth comes from a pinned token file (called literally "token") within the same directory as the binary.

Every request must include the token in the `owo` header:

```text
owo: <token>
```

api
============

### Search recordings

```sh
curl -sS -G 'http://localhost:20500/ws/2/recording/' \
  -H 'owo: <token>' \
  --data-urlencode 'query=artist:"Boards of Canada"' \
  --data-urlencode 'limit=100' \
  --data-urlencode 'fmt=json'
```

`query` supports `recording:"..."`, `artist:"..."`, and `release:"..."` terms combined with `AND`. `limit` defaults to `25` and is capped at `100`.

Response fields: recordings with `id`, `title`, `score`, `artist-credit`, and `releases`.

### Lookup recording

```sh
curl -sS 'http://localhost:20500/ws/2/recording/<musicbrainz-id>' -H 'owo: <token>'
```

Response fields: `id`, `title`, `artist-credit`, `releases`, `genres`, and `tags`.

### Lookup release

```sh
curl -sS 'http://localhost:20500/ws/2/release/<musicbrainz-id>' -H 'owo: <token>'
```

Response fields: `id`, `title`, `date`, `artist-credit`, `label-info`, `media` with tracks, `genres`, and `tags`.

