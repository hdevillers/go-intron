package feature

// The Strand type allows to properly manage strand information of an intron
type Strand byte

// Allowed values
const (
	Unknown Strand = '.'
	Plus    Strand = '+'
	Minus   Strand = '-'
)

// Normalize the strand value according to an input byte
func (s Strand) Normalize() Strand {
	if s == Plus || s == Minus {
		return s
	}
	return Unknown
}
