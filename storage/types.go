package aetherbase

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
	Isnull bool
}

func NewInt(val int) Value {
	return Value{Kind: INT, Int: val}
}

func NewText(val string) Value {
	return Value{Kind: TEXT, Text: val}
}

func NewNull(kind DataType) Value {
	return Value{Isnull: true}
}
