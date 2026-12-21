package intron

import (
	"bytes"
	"fmt"

	"github.com/hdevillers/go-intron/internal/feature"
)

// Define Intron object
type Intron struct {
	SeqID  string
	Start  int
	End    int
	Strand feature.Strand
	Seq    []byte
}

// Intron contructor
func NewIntron(seqID string, start, end int, strand feature.Strand) (Intron, error) {
	if start < 0 {
		return Intron{}, fmt.Errorf("intron start coordinate (%d) is less than 1", start)
	}
	if end <= start {
		return Intron{}, fmt.Errorf("intron end coordinate (%d) is less than start coordinate (%d)", end, start)
	}
	return Intron{SeqID: seqID, Start: start, End: end, Strand: strand.Normalize()}, nil
}

// Get intron length
func (i Intron) Length() int {
	return i.End - i.Start + 1
}

// Set the intron sequence from the chromosome one
func (i *Intron) SetSeq(chr []byte) error {
	if i.End > len(chr) {
		return fmt.Errorf("intron end coordinate out (%d) of the provided sequence (length: %d)", i.End, len(chr))
	}
	if i.Strand == feature.Minus {
		i.Seq = revComp(bytes.Clone(chr[(i.Start - 1):i.End]))
	} else {
		i.Seq = bytes.Clone(chr[(i.Start - 1):i.End])
	}
	return nil
}
