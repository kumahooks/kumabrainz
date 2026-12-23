package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
	"io"
)

func (builder *builder) loadCoreArchive(ctx context.Context, archivePath string) (archiveMetadata, error) {
	metadata, err := walkArchive(ctx, archivePath, func(tableName string, reader io.Reader) error {
		switch tableName {
		case "artist":
			return builder.loadArtists(ctx, reader)
		case "artist_credit_name":
			return builder.loadArtistCreditEntries(ctx, reader)
		case "genre":
			return builder.loadGenreNames(ctx, reader)
		case "label":
			return builder.loadLabels(ctx, reader)
		case "release_status":
			return builder.loadReleaseStatuses(ctx, reader)
		case "release":
			return builder.loadReleases(ctx, reader)
		case "release_country":
			return builder.loadReleaseCountries(ctx, reader, true)
		case "release_unknown_country":
			return builder.loadReleaseCountries(ctx, reader, false)
		case "release_label":
			return builder.loadReleaseLabels(ctx, reader)
		case "medium":
			return builder.loadMedia(ctx, reader)
		case "recording":
			return builder.loadRecordings(ctx, reader)
		case "track":
			return builder.loadTracks(ctx, reader)
		default:
			return nil
		}
	})
	if err != nil {
		return metadata, err
	}

	if err := validateCoreArchiveMetadata(metadata); err != nil {
		return metadata, err
	}

	return metadata, nil
}

func (builder *builder) loadArtists(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertArtistQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadArtists] prepare artists insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 19, func(row *copyRow) error {
			id, err := row.integer(0)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(id, row.text(1), row.text(2)); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadArtists] insert artist %d: %w", id, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadArtists", "artists")
	return nil
}

func (builder *builder) loadArtistCreditEntries(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertArtistCreditEntryQuery)
		if err != nil {
			return fmt.Errorf(
				"[musicbrainzloader:loadArtistCreditEntries] prepare artist_credit_entries insert: %w",
				err,
			)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 5, func(row *copyRow) error {
			artistCreditID, err := row.integer(0)
			if err != nil {
				return err
			}
			position, err := row.integer(1)
			if err != nil {
				return err
			}
			artistID, err := row.integer(2)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(
				artistCreditID,
				position,
				artistID,
				row.text(3),
				row.text(4),
			); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadArtistCreditEntries] insert artist credit entry: %w", err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadArtistCreditEntries", "artist_credit_entries")
	return nil
}

func (builder *builder) loadGenreNames(ctx context.Context, reader io.Reader) error {
	if err := forEachRow(ctx, reader, 6, func(row *copyRow) error {
		builder.genreNames[row.text(2)] = struct{}{}
		return nil
	}); err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadGenreNames", "genre")
	return nil
}

func (builder *builder) loadLabels(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertLabelQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadLabels] prepare labels insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 16, func(row *copyRow) error {
			id, err := row.integer(0)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(id, row.text(1), row.text(2)); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadLabels] insert label %d: %w", id, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadLabels", "labels")
	return nil
}

func (builder *builder) loadReleaseStatuses(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertReleaseStatusQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseStatuses] prepare release_statuses insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 6, func(row *copyRow) error {
			id, err := row.integer(0)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(id, row.text(1)); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadReleaseStatuses] insert release status %d: %w", id, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadReleaseStatuses", "release_statuses")
	return nil
}

func (builder *builder) loadReleases(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertReleaseQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleases] prepare releases insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 14, func(row *copyRow) error {
			id, err := row.integer(0)
			if err != nil {
				return err
			}
			artistCreditID, err := row.integer(3)
			if err != nil {
				return err
			}
			statusID, hasStatus, err := row.nullableInteger(5)
			if err != nil {
				return err
			}
			var statusArgument any
			if hasStatus {
				statusArgument = statusID
			}

			if _, err := statement.Exec(
				id,
				row.text(1),
				row.text(2),
				artistCreditID,
				statusArgument,
			); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadReleases] insert release %d: %w", id, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadReleases", "releases")
	return nil
}

func (builder *builder) loadMedia(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertMediumQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadMedia] prepare media insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 9, func(row *copyRow) error {
			mediumID, err := row.integer(0)
			if err != nil {
				return err
			}
			releaseID, err := row.integer(1)
			if err != nil {
				return err
			}
			position, err := row.integer(2)
			if err != nil {
				return err
			}

			if _, err := statement.Exec(releaseID, position, mediumID); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadMedia] insert medium %d: %w", mediumID, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadMedia", "media")
	return nil
}

func (builder *builder) loadReleaseLabels(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		if _, err := transaction.ExecContext(ctx, createReleaseLabelStagingQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseLabels] create release label staging table: %w", err)
		}

		statement, err := transaction.PrepareContext(ctx, insertReleaseLabelStagingQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseLabels] prepare release label staging insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 5, func(row *copyRow) error {
			sourceID, err := row.integer(0)
			if err != nil {
				return err
			}
			releaseID, err := row.integer(1)
			if err != nil {
				return err
			}
			labelID, hasLabel, err := row.nullableInteger(2)
			if err != nil {
				return err
			}
			var labelArgument any
			if hasLabel {
				labelArgument = labelID
			}

			if _, err := statement.Exec(releaseID, sourceID, labelArgument); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadReleaseLabels] stage release label: %w", err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		if _, err := transaction.ExecContext(ctx, insertReleaseLabelsQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseLabels] populate release_labels: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, dropReleaseLabelStagingQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseLabels] drop release label staging table: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadReleaseLabels", "release_labels")
	return nil
}

func (builder *builder) loadReleaseCountries(ctx context.Context, reader io.Reader, hasCountry bool) error {
	expectedFields := 4
	if hasCountry {
		expectedFields = 5
	}

	tableName := "release_unknown_country"
	yearIndex := 1
	if hasCountry {
		tableName = "release_country"
		yearIndex = 2
	}

	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertStagedReleaseDateQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseCountries] prepare date staging insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, expectedFields, func(row *copyRow) error {
			releaseID, err := row.integer(0)
			if err != nil {
				return err
			}

			year, month, day, err := dateFromRow(row, yearIndex)
			if err != nil {
				return err
			}

			if _, err := statement.Exec(releaseID, year, month, day); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadReleaseCountries] stage release date: %w", err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadReleaseCountries", tableName)
	return nil
}

func (builder *builder) loadRecordings(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertRecordingQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadRecordings] prepare recordings insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 9, func(row *copyRow) error {
			id, err := row.integer(0)
			if err != nil {
				return err
			}
			artistCreditID, err := row.integer(3)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(id, row.text(1), row.text(2), artistCreditID); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadRecordings] insert recording %d: %w", id, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadRecordings", "recordings")
	return nil
}

func (builder *builder) loadTracks(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertStagedTrackQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadTracks] prepare staged_tracks insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 12, func(row *copyRow) error {
			trackID, err := row.integer(0)
			if err != nil {
				return err
			}
			recordingID, err := row.integer(2)
			if err != nil {
				return err
			}
			mediumID, err := row.integer(3)
			if err != nil {
				return err
			}
			position, err := row.integer(4)
			if err != nil {
				return err
			}
			isDataTrack, err := row.boolean(11)
			if err != nil {
				return err
			}
			isDataTrackArgument := 0
			if isDataTrack {
				isDataTrackArgument = 1
			}

			if _, err := statement.Exec(
				trackID,
				row.text(1),
				mediumID,
				position,
				row.text(5),
				row.text(6),
				recordingID,
				isDataTrackArgument,
			); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadTracks] stage track %d: %w", trackID, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadTracks", "staged_tracks")
	return nil
}
