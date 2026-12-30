package storage

import (
	"testing"
)

func TestFilterOnTable(t *testing.T) {
	t1 := Table{Name: "t1", Cols: []Column{{Name: "id", Type: INT}}}
	r := Row{NewInt(10)}
	err := t1.Insert(r)
	if err != nil {
		t.Fatal("failed to insert")
	}
	r = Row{NewInt(20)}
	err = t1.Insert(r)
	if err != nil {
		t.Fatal("failed to insert")
	}
	r = Row{NewInt(30)}
	err = t1.Insert(r)
	if err != nil {
		t.Fatal("failed to insert")
	}

	pred := func(r Row) bool {
		return r[0].Int > 15
	}

	rows := Collect(NewFilter(NewScan(&t1), pred))
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}

	if rows[0][0].Int != 20 || rows[1][0].Int != 30 {
		t.Fatalf("expected 20 and 30, got %v and %v", rows[0][0].Int, rows[1][0].Int)
	}
}
