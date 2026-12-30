package storage

type Filter struct {
	child     Operator
	predicate func(Row) bool
}

func NewFilter(child Operator, pred func(Row) bool) *Filter {
	return &Filter{child: child, predicate: pred}
}

func (f *Filter) Next() (Row, bool) {
	for {
		row, ok := f.child.Next()
		if !ok {
			return nil, false
		}
		if f.predicate(row) {
			return row, true
		}
	}

}
