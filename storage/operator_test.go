package storage

import "testing"

func TestCollector_test(t *testing.T) {
	t1 := Table{Name: "t1", Cols: []Column{{Name: "id", Type: INT}}}
	t1.Insert(Row{NewInt(10)})
	t1.Insert(Row{NewInt(20)})

	rows := Collect(NewScan(&t1))
	t.Log(rows)
}
