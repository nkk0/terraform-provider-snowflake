package resources

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_fileFormatIDFromString(t *testing.T) {
	t.Run("parses the documented pipe-delimited id", func(t *testing.T) {
		id, err := fileFormatIDFromString("UTIL_DB|PUBLIC|SINGLE_COLUMN_ROWS")

		require.NoError(t, err)
		require.Equal(t, &fileFormatID{DatabaseName: "UTIL_DB", SchemaName: "PUBLIC", FileFormatName: "SINGLE_COLUMN_ROWS"}, id)
	})

	t.Run("round-trips names containing the delimiter", func(t *testing.T) {
		original := &fileFormatID{DatabaseName: "db", SchemaName: "schema", FileFormatName: "weird|name"}
		stringID, err := original.String()
		require.NoError(t, err)

		parsed, err := fileFormatIDFromString(stringID)

		require.NoError(t, err)
		require.Equal(t, original, parsed)
	})

	t.Run("explains the expected format for a quoted fully-qualified id", func(t *testing.T) {
		// Previously this failed with a bare `not CSV compatible`, which did not mention the id,
		// the expected format, or the underlying problem.
		_, err := fileFormatIDFromString(`"UTIL_DB"."PUBLIC"."SINGLE_COLUMN_ROWS"`)

		require.ErrorContains(t, err, `unable to read the file format resource id "\"UTIL_DB\".\"PUBLIC\".\"SINGLE_COLUMN_ROWS\""`)
		require.ErrorContains(t, err, `expected the pipe-delimited format "database_name|schema_name|file_format_name"`)
	})

	t.Run("explains the expected format for an unquoted fully-qualified id", func(t *testing.T) {
		// No pipes, so the whole id parses as a single part. Previously this failed with the
		// misleading `4 fields allowed`.
		_, err := fileFormatIDFromString("UTIL_DB.PUBLIC.SINGLE_COLUMN_ROWS")

		require.ErrorContains(t, err, `unexpected number of parts 1 in file format resource id "UTIL_DB.PUBLIC.SINGLE_COLUMN_ROWS", expected 3 in a form of "database_name|schema_name|file_format_name"`)
	})

	t.Run("errors on too many parts", func(t *testing.T) {
		_, err := fileFormatIDFromString("a|b|c|d")

		require.ErrorContains(t, err, `unexpected number of parts 4`)
	})

	t.Run("errors on a multiline id", func(t *testing.T) {
		_, err := fileFormatIDFromString("a|b|c\nd|e|f")

		require.ErrorContains(t, err, `unexpected number of lines 2`)
	})
}
