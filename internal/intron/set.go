package intron

import "github.com/hdevillers/go-intron/internal/feature"

// Object Set: to manage a collection of introns from the same sequence
type Key struct{ Start, End int }

type Set struct {
	SeqID   string
	introns map[Key]*Intron
	links   map[Key]map[Key]int
}

func NewSet(seqID string) *Set {
	return &Set{
		SeqID:   seqID,
		introns: make(map[Key]*Intron),
		links:   make(map[Key]map[Key]int),
	}
}

// Add a new intron in the set
func (s *Set) Add(start, end int, strand feature.Strand) (*Intron, error) {
	k := Key{start, end}
	// Check if the intron is already stored in the set
	if in, ok := s.introns[k]; ok {
		// NOTE: it could be important to check if the introns have different strands
		if in.Strand == feature.Unknown {
			in.Strand = strand.Normalize()
		}
		return in, nil
	}
	in, err := NewIntron(s.SeqID, start, end, strand)
	if err != nil {
		return nil, err
	}
	s.introns[k] = &in
	return &in, nil
}

// Set a sequence to all introns of the set
func (s *Set) SetSeq(chr []byte) error {
	for _, in := range s.introns {
		err := in.SetSeq(chr)
		if err != nil {
			return err
		}
	}
	return nil
}
