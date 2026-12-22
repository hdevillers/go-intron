package feature

import (
	"fmt"
	"maps"
	"slices"
)

type Feature struct {
	seqID      string
	kind       string
	location   Location
	qualifiers map[string][]string
	parents    []*Feature
	children   []*Feature
}

// Simple getters
func (f *Feature) SeqID() string { return f.seqID }
func (f *Feature) Type() string  { return f.kind }

// Manage feature location
func (f *Feature) Location() Location { return f.location }

// Manage parent/children
func (f *Feature) hasDescendant(target *Feature) bool {
	if f == target {
		return true
	}
	for _, c := range f.children {
		if c.hasDescendant(target) {
			return true
		}
	}
	return false
}

func (f *Feature) AddChild(c *Feature) error {
	if c.hasDescendant(f) {
		return fmt.Errorf("found a cycle inside feature hierarchy: %s cannot be parent of %s", f, c)
	}
	f.children = append(f.children, c)
	c.parents = append(c.parents, f)
	return nil
}

func (f *Feature) CountChildren() int {
	if f.children == nil {
		return 0
	}
	return len(f.children)
}

func (f *Feature) CountParents() int {
	if f.parents == nil {
		return 0
	}
	return len(f.parents)
}

func (f *Feature) Children() []*Feature {
	return f.children // Protect it with a slices.Clone?
}

func (f *Feature) Parents() []*Feature {
	return f.parents // Protect it with a slices.Clone?
}

// Manage qualifiers
func (f *Feature) CountQualifierValues(q string) int {
	v, ok := f.qualifiers[q]
	if ok {
		return len(v)
	}
	return 0
}

func (f *Feature) AddQualifierValue(q, v string) int {
	n := f.CountQualifierValues(q)
	if n == 0 {
		f.qualifiers[q] = []string{v}
	} else {
		f.qualifiers[q] = append(f.qualifiers[q], v)
	}
	return n + 1
}

func (f *Feature) GetQualifierValues(q string) []string {
	v, ok := f.qualifiers[q]
	if ok {
		return v
	}
	return []string{}
}

func (f *Feature) FlushQualifierValues(q string) int {
	n := f.CountQualifierValues(q)
	if n > 0 {
		delete(f.qualifiers, q)
	}
	return n
}

func (f *Feature) ListQualifiers() []string {
	q := slices.Sorted(maps.Keys(f.qualifiers))
	if q == nil {
		q = []string{}
	}
	return q
}
