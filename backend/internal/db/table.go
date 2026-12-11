package db

import (
	"fmt"
	"sort"
)

// Kind is the Go-side type family of a column, used to coerce the loosely
// typed values games send (numbers as strings, "true"/"false") the way MySQL
// silently did.
type Kind int

const (
	KInt Kind = iota
	KBigInt
	KBool
	KString
	KTime
	KJSON
	KFloat
)

// Column describes one column of a table.
type Column struct {
	Name        string
	Kind        Kind
	Nullable    bool
	HasDefault  bool
	OnUpdateNow bool
}

// Table is the metadata generated from the SQLAlchemy models.
type Table struct {
	Name    string
	Columns []Column
	PK      []string
	Uniques [][]string

	byName map[string]*Column
}

var tables = map[string]*Table{}

func register(t *Table) {
	t.byName = make(map[string]*Column, len(t.Columns))
	for i := range t.Columns {
		t.byName[t.Columns[i].Name] = &t.Columns[i]
	}
	tables[t.Name] = t
}

// T returns the table named name and panics if it does not exist. Table
// names are fixed at compile time, so a typo is a programming error.
func T(name string) *Table {
	t, ok := tables[name]
	if !ok {
		panic(fmt.Sprintf("db: unknown table %q", name))
	}
	return t
}

// Lookup returns the table if it exists.
func Lookup(name string) (*Table, bool) {
	t, ok := tables[name]
	return t, ok
}

// TableNames lists every known table, sorted.
func TableNames() []string {
	out := make([]string, 0, len(tables))
	for n := range tables {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Col returns a column by name.
func (t *Table) Col(name string) (*Column, bool) {
	c, ok := t.byName[name]
	return c, ok
}

// HasCol reports whether the column exists.
func (t *Table) HasCol(name string) bool {
	_, ok := t.byName[name]
	return ok
}

// ColumnNames lists the column names in table order.
func (t *Table) ColumnNames() []string {
	out := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		out[i] = c.Name
	}
	return out
}

// HasID reports whether the table has an integer "id" primary key.
func (t *Table) HasID() bool {
	return len(t.PK) == 1 && t.PK[0] == "id"
}
