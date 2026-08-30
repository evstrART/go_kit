package sql

type Plain struct {
	value string
}

var _ = Expr(Plain{})

func NewPlain(value string) Plain {
	return Plain{value: value}
}

func (p Plain) GetRaw() string {
	return p.value
}

func (p Plain) IsSimple() bool {
	return true
}

func (p Plain) ToSQL() string {
	return p.value
}
