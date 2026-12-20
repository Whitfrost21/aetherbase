package storage

import "testing"

func TestScanOnTable(t *testing.T) {
	t1 := Table{Name: "t1", Cols: []Column{{Name: "id", Type: INT}}}
	r := Row{NewInt(10)}
	err := t1.Insert(r)
	if err != nil {
		t.Fatal("failed to insert")
	}
	r = Row{NewInt(20)}
	err = t1.Insert(r)
	if err != nil {
		t.Fatal("falied to insert")
	}

	scanner := NewScan(&t1)

	//row1 with 10
	row1, ok := scanner.Next()
	if !ok {
		t.Fatal("expected true got false")
	}
	if row1[0].Int != 10 {
		t.Fatal("expected 10 got", row1[0].Int)
	}

	//row2 with 20
	row2, ok := scanner.Next()
	if !ok {
		t.Fatal("expected true got false")
	}
	if row2[0].Int != 20 {
		t.Fatal("expected 20 got", row2[0].Int)
	}

	//return false case
	_, ok = scanner.Next()
	if ok {
		t.Fatal("expected false got true")
	}

}
