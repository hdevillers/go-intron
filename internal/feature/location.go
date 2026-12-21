package feature

import (
	"errors"
	"fmt"
)

type Span struct {
	start int
	end   int
}

func NewSpan(start, end int) (Span, error) {
	if start < 1 {
		return Span{}, fmt.Errorf("segment start coordinate < 1 (%d)", start)
	}
	if end < start {
		return Span{}, fmt.Errorf("bad segment coordinates: end (%d) < start (%d)", end, start)
	}
	return Span{start, end}, nil
}

func (s Span) Start() int { return s.start }
func (s Span) End() int   { return s.end }
func (s Span) Len() int   { return s.end - s.start + 1 }

// Location builder used during file parsing
type LocationBuilder struct {
	spans  []Span
	strand Strand
}

func NewLocationBuilder(start, end int, strand Strand) (LocationBuilder, error) {
	sp, err := NewSpan(start, end)
	if err != nil {
		return LocationBuilder{}, err
	}
	return LocationBuilder{[]Span{sp}, strand.Normalize()}, nil
}

func (b *LocationBuilder) Add(start, end int, strand Strand) error {
	sp, err := NewSpan(start, end)
	if err != nil {
		return err
	}
	if len(b.spans) > 0 && strand.Normalize() != b.strand {
		return errors.New("combining a location with different strand")
	}
	b.strand = strand.Normalize()
	b.spans = append(b.spans, sp)
	return nil
}

func (b *LocationBuilder) Build() (Location, error) {
	return NewLocation(b.strand, b.spans...)
}

type Location struct {
	spans  []Span
	strand Strand
}

func NewLocation(strand Strand, spans ...Span) (Location, error) {
	return Location{}, nil
}
