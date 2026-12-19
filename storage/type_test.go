package storage

import "testing"

func TestAddRejectWrongRows(t *testing.T) {
	t1 := Table{Name: "t1", Cols: []Column{{Name: "id", Type: INT}}}
	r := Row{NewText("hello")}
	err := t1.Insert(r)
	if err == nil {
		t.Fatal("expected error got nil")
	}
}

func TestInsertStoreValidRow(t *testing.T) {
	t1 := Table{Name: "t1", Cols: []Column{{Name: "id", Type: INT}}}
	r := Row{NewInt(10)}
	err := t1.Insert(r)
	if err != nil {
		t.Fatal("failed to insert the row")
	}
	if len(t1.Rows) != 1 {
		t.Fatal("expected one record to be inserted,got", len(t1.Rows))
	}
}

func TestCheckRowlen(t *testing.T) {
	t1 := Table{Name: "t1", Cols: []Column{{Name: "id", Type: INT}}}
	r := Row{NewInt(10), NewInt(20)}
	err := t1.Insert(r)
	if err == nil {
		t.Fatal("expected error got nil")
	}
}
