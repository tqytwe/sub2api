//go:build unit

package repository

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// usageLogTestInsertColumnIndex maps the SELECT/INSERT argument order used by
// usage log tests without duplicating a positional index that changes whenever
// a new persisted usage field is added.
func usageLogTestInsertColumnIndex(t *testing.T, column string) int {
	t.Helper()
	columns := strings.Split(usageLogSelectColumns, ", ")
	index := -1
	for i, name := range columns {
		if strings.TrimSpace(name) == column {
			index = i - 1 // the SELECT list starts with generated id
			break
		}
	}
	require.GreaterOrEqual(t, index, 0, "usage log column %q must exist", column)
	require.Less(t, index, len(usageLogInsertArgTypes), "usage log column %q must map to an insert argument", column)
	return index
}
