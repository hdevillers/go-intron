package gff

import (
	"slices"

	"github.com/hdevillers/go-intron/internal/feature"
)

type Annotation struct {
	hierarchy []*feature.Feature
	byID      map[string]*feature.Feature
	Warnings  []string
}

// Get the hierarchy
func (a *Annotation) Hierarchy() []*feature.Feature {
	// Protect it by returning a clone
	return slices.Clone(a.hierarchy)
}

func (a *Annotation) ByID(id string) (*feature.Feature, bool) {
	// Return the original pointer
	f, ok := a.byID[id]
	return f, ok
}
