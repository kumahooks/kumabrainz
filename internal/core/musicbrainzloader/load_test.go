package musicbrainzloader

import "testing"

func TestValidateCoreArchiveMetadata(t *testing.T) {
	valid := archiveMetadata{
		timestamp:           "2026-12-16T00:28:10Z",
		schemaSequence:      "31",
		replicationSequence: "12345",
	}

	if err := validateCoreArchiveMetadata(valid); err != nil {
		t.Fatalf("valid metadata: %v", err)
	}

	tests := []struct {
		name     string
		metadata archiveMetadata
	}{
		{
			name: "missing schema",
			metadata: archiveMetadata{
				timestamp:           valid.timestamp,
				replicationSequence: valid.replicationSequence,
			},
		},
		{
			name: "unsupported schema",
			metadata: archiveMetadata{
				timestamp:           valid.timestamp,
				schemaSequence:      "30",
				replicationSequence: valid.replicationSequence,
			},
		},
		{
			name: "missing timestamp",
			metadata: archiveMetadata{
				schemaSequence:      valid.schemaSequence,
				replicationSequence: valid.replicationSequence,
			},
		},
		{
			name: "missing replication",
			metadata: archiveMetadata{
				timestamp:      valid.timestamp,
				schemaSequence: valid.schemaSequence,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validateCoreArchiveMetadata(test.metadata); err == nil {
				t.Fatal("validateCoreArchiveMetadata: got nil error, want failure")
			}
		})
	}
}

func TestValidateArchiveMetadataAcceptsDifferentSchemaForComparison(t *testing.T) {
	err := validateArchiveMetadata(archiveMetadata{
		timestamp:           "2026-12-16T00:28:10Z",
		schemaSequence:      "30",
		replicationSequence: "12345",
	})
	if err != nil {
		t.Fatalf("validateArchiveMetadata: %v", err)
	}
}
