package storage

type Scan struct {
	position int
	table    *Table
}

func NewScan(t *Table) *Scan {
	return &Scan{
		position: 0,
		table:    t,
	}
}

func (s *Scan) Next() (Row, bool) {
	if s.position >= len(s.table.Rows) {
		return nil, false
	}
	curr_row := s.table.Rows[s.position]
	s.position++
	return curr_row, true
}
