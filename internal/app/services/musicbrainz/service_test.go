package musicbrainzservice

import (
	"database/sql"
	"errors"
	"testing"

	musicbrainzrepository "kumabrainz/internal/app/repositories/musicbrainz"
)

func TestBuildFTSQuery_ValidQueries(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected string
	}{
		{
			name:     "all wired fields",
			query:    `recording:"Song Title" AND artist:"Artist Name" AND release:"Album Title"`,
			expected: `title:"Song Title" AND artist:"Artist Name" AND release:"Album Title"`,
		},
		{
			name:     "single field",
			query:    `recording:"Song"`,
			expected: `title:"Song"`,
		},
		{
			name:     "escaped quotes and backslash",
			query:    `recording:"A \"B\" \\ C"`,
			expected: `title:"A ""B"" \ C"`,
		},
		{
			name:     "lowercase operator and field",
			query:    `recording:"Song" and artist:"Artist"`,
			expected: `title:"Song" AND artist:"Artist"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ftsQuery, err := buildFTSQuery(test.query)
			if err != nil {
				t.Fatalf("buildFTSQuery: %v", err)
			}
			if ftsQuery != test.expected {
				t.Fatalf("buildFTSQuery: got %q, want %q", ftsQuery, test.expected)
			}
		})
	}
}

func TestBuildFTSQuery_InvalidQueries(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "empty", query: ""},
		{name: "missing quotes", query: `recording:Song`},
		{name: "unknown field", query: `album:"Song"`},
		{name: "unterminated quote", query: `recording:"Song`},
		{name: "unterminated escape", query: `recording:"Song\`},
		{name: "empty value", query: `recording:"   "`},
		{name: "unsupported operator", query: `recording:"Song" OR artist:"Artist"`},
		{name: "trailing operator", query: `recording:"Song" AND`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildFTSQuery(test.query)
			if !errors.Is(err, ErrInvalidQuery) {
				t.Fatalf("buildFTSQuery: got %v, want ErrInvalidQuery", err)
			}
		})
	}
}

func TestFormatDate(t *testing.T) {
	valid := func(value int64) sql.NullInt64 {
		return sql.NullInt64{Int64: value, Valid: true}
	}

	tests := []struct {
		name     string
		year     sql.NullInt64
		month    sql.NullInt64
		day      sql.NullInt64
		expected string
	}{
		{name: "missing date", expected: ""},
		{name: "year only", year: valid(2020), expected: "2020"},
		{name: "year and month", year: valid(2020), month: valid(1), expected: "2020-01"},
		{
			name:     "full date",
			year:     valid(2020),
			month:    valid(1),
			day:      valid(2),
			expected: "2020-01-02",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := formatDate(test.year, test.month, test.day); got != test.expected {
				t.Fatalf("formatDate: got %q, want %q", got, test.expected)
			}
		})
	}
}

func TestSplitTags(t *testing.T) {
	genres, tags := splitTags([]musicbrainzrepository.TagRecord{
		{Name: "mood", IsGenre: false},
		{Name: "rock", IsGenre: true},
	})

	if len(genres) != 1 || genres[0].Name != "rock" {
		t.Fatalf("genres: got %v, want [rock]", genres)
	}
	if len(tags) != 2 || tags[0].Name != "mood" || tags[1].Name != "rock" {
		t.Fatalf("tags: got %v, want [mood rock]", tags)
	}
}

func TestSearchScore(t *testing.T) {
	if score := searchScore(0, 0, 0); score != 100 {
		t.Fatalf("top score: got %d, want 100", score)
	}
	if score := searchScore(5, 10, 1); score != 50 {
		t.Fatalf("relative score: got %d, want 50", score)
	}
	if score := searchScore(0, 10, 1); score != 0 {
		t.Fatalf("zero confidence score: got %d, want 0", score)
	}
}
