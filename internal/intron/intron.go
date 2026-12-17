package intron

import (
	"bytes"
	"fmt"
)

// Define Intron object
type Intron struct {
	SeqID  string
	Start  int
	End    int
	Strand Strand
	Seq    []byte
}

// Intron contructor
func NewIntron(seqID string, start, end int, strand Strand) (Intron, error) {
	if start < 0 {
		return Intron{}, fmt.Errorf("intron start coordinate (%d) is less than 1", start)
	}
	if end <= start {
		return Intron{}, fmt.Errorf("intron end coordinate (%d) is less than start coordinate (%d)", end, start)
	}
	return Intron{SeqID: seqID, Start: start, End: end, Strand: strand.normalize()}, nil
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
	if i.Strand == Minus {
		i.Seq = revComp(bytes.Clone(chr[(i.Start - 1):i.End]))
	} else {
		i.Seq = bytes.Clone(chr[(i.Start - 1):i.End])
	}
	return nil
}
