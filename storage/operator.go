package storage

type Operator interface {
	Next() (Row, bool)
}

func Collect(op Operator) []Row {
	rows := []Row{}
	for {
		row, ok := op.Next()
		if !ok {
			break
		}
		rows = append(rows, row)
	}
	return rows
}
