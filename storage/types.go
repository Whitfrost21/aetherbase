// Package storage
package storage

import "fmt"

type DataType int

const (
	INT DataType = iota
	TEXT
)

type Column struct {
	Name string
	Type DataType
}

type Value struct {
	Kind   DataType
	Int    int
	Text   string
	IsNull bool
}

func NewInt(val int) Value {
	return Value{Kind: INT, Int: val}
}

func NewText(val string) Value {
	return Value{Kind: TEXT, Text: val}
}

func NewNull(kind DataType) Value {
	return Value{Kind: kind, IsNull: true}
}

type Row []Value
type Table struct {
	Name string
	Cols []Column
	Rows []Row
}

func (t *Table) Insert(r Row) error {

	if len(r) != len(t.Cols) {
		return fmt.Errorf("expected %d values got %d", len(t.Cols), len(r))
	}
	for i, v := range r {
		if v.Kind != t.Cols[i].Type {
			return fmt.Errorf("Column %v expects %v,got %v", t.Cols[i].Name, t.Cols[i].Type, v.Kind)
		}
	}
	t.Rows = append(t.Rows, r)
	return nil
}
