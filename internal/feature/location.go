package feature

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"slices"
)

// Atomic location element (just a span!)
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

// Location object
type Location struct {
	spans  []Span
	strand Strand
}

// Location constructor (used by LocationBuilder)
func NewLocation(strand Strand, spans ...Span) (Location, error) {
	if len(spans) == 0 {
		return Location{}, errors.New("trying to create an empty location")
	}
	s := slices.Clone(spans)
	for i, sp := range s {
		if sp.Len() == 0 {
			return Location{}, fmt.Errorf("the %d segment is empty (non-initialized Span)", i+1)
		}
	}
	slices.SortFunc(s, func(a, b Span) int { return cmp.Compare(a.Start(), b.Start()) })
	return Location{spans: s, strand: strand.Normalize()}, nil
}

// Location start (return -1 if unset)
func (l Location) Start() int {
	if len(l.spans) > 0 {
		return l.spans[0].Start()
	}
	return -1 // return 0 if empty
}

// Location end (return -1 if unset)
func (l Location) End() int {
	e := -1 // return 0 if empty
	for _, sp := range l.spans {
		if sp.End() > e {
			e = sp.End()
		}
	}
	return e
}

// Location strand
func (l Location) Strand() Strand {
	return l.strand
}

// Iterator over spans
func (l Location) All() iter.Seq[Span] {
	return slices.Values(l.spans)
}

// Total length (from start to end)
func (l Location) TotalLen() int {
	if len(l.spans) == 0 {
		return 0
	}
	return l.End() - l.Start() + 1
}

// Spliced length (sum of span lengths)
func (l Location) SplicedLen() int {
	sl := 0
	for _, sp := range l.spans {
		sl += sp.Len()
	}
	return sl
}
