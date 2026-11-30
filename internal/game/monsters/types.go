package monsters

import (
	"fmt"
	"strconv"
	"strings"
)

// TypeTable is a content pack's monster type table: the generic type set with the
// nil-safe receivers a lazily-loaded pack needs, so a registry built before the
// corpus loads answers "no such type" instead of panicking, and a table that was
// never built answers the same.
//
// Row order is the content corpus's order, so an index is stable for a given
// corpus. The schema that fills it is content's (Diablo: the monstdat.tsv column
// mapping in internal/diablo/monsters).
type TypeTable struct {
	set *TypeSet
}

// NewTypeTable builds a table over already-emitted types, in the caller's order.
func NewTypeTable(types []Type) *TypeTable {
	return &TypeTable{set: NewTypeSet(types)}
}

// At returns the type's stat block, ok=false for an index outside the table.
func (t *TypeTable) At(index int) (Type, bool) {
	if t == nil {
		return Type{}, false
	}

	return t.set.At(index)
}

// IndexOf resolves a type id ("MT_RFALLSP") to its type index.
func (t *TypeTable) IndexOf(id string) (int, bool) {
	if t == nil {
		return 0, false
	}

	return t.set.IndexOf(id)
}

// Len reports how many types the table holds.
func (t *TypeTable) Len() int {
	if t == nil {
		return 0
	}

	return t.set.Len()
}

// RowInt reads one numeric column of a corpus row by index, naming the row's key and
// the column in the error so a broken fixture is diagnosable. The cell is trimmed:
// a corpus padded by a spreadsheet still parses.
func RowInt(row []string, index int, key, column string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(row[index]))
	if err != nil {
		return 0, fmt.Errorf("row %s column %s %q: %w", key, column, row[index], err)
	}

	return value, nil
}

// RowIntList parses one comma-separated integer column of exactly width entries,
// which is how a corpus declares a fixed-length list (Diablo: frames[6], rate[6]).
func RowIntList(value string, width int) ([]int, error) {
	parts := strings.Split(value, ",")
	if len(parts) != width {
		return nil, fmt.Errorf("%d entries, want %d", len(parts), width)
	}

	out := make([]int, width)

	for i, part := range parts {
		parsed, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("entry %d %q: %w", i, part, err)
		}

		out[i] = parsed
	}

	return out, nil
}
