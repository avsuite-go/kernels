// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

// Package kernel selects the fastest available version of a hot function.
//
// A kernel table is the only place where an accelerated version connects to the code that uses it.
// Each table starts with a plain Go function, which is the reference for the other versions.
package kernel

import (
	"iter"
	"slices"
)

// These are the usual names of the versions. The package vec has the names of the versions that use its vectors.
const (
	Plain    = "plain"
	Assembly = "asm"
)

// Table holds the versions of one hot function. F is the function type.
//
// Fill a table only from init functions. After that, a table is safe for concurrent use.
type Table[F any] struct {
	// Best is the version that callers use.
	Best F

	variants []variant[F] // The versions in assembly are the last ones.
	assembly int          // The number of versions in assembly.
}

// variant is one named version of a hot function.
type variant[F any] struct {
	name string
	fn   F
}

// New makes a table that contains only the plain Go version.
//
// Parameters:
//   - plain: the reference version. It must operate on each CPU.
func New[F any](plain F) *Table[F] {
	return &Table[F]{Best: plain, variants: []variant[F]{{Plain, plain}}}
}

// Add puts an accelerated version in the table. It becomes the best one if the table has no version in assembly.
// Add versions in order of speed, with the fastest version last.
//
// Parameters:
//   - name: the name of the version in test and benchmark output.
//   - fn: the accelerated version. It must give the same output as the plain version.
//     If it does not, the comment of the table must tell it.
//   - supported: false if this CPU cannot run fn. Add then ignores the version.
func (t *Table[F]) Add(name string, fn F, supported bool) {
	if !supported {
		return
	}
	t.variants = slices.Insert(t.variants, len(t.variants)-t.assembly, variant[F]{name, fn})
	t.Best = t.variants[len(t.variants)-1].fn
}

// AddAssembly puts a version in assembly in the table. It is better than all versions of [Table.Add], also if a subsequent call adds
// them. Go calls the init functions in the order of the file names, so x_asm.go comes before x_vector.go.
//
// Parameters:
//   - fn, supported: refer to Table.Add.
func (t *Table[F]) AddAssembly(fn F, supported bool) {
	if !supported {
		return
	}
	t.variants = append(t.variants, variant[F]{Assembly, fn})
	t.assembly++
	t.Best = fn
}

// All returns the name and function of each version that this CPU supports. The plain version is first.
// Tests and benchmarks use it to compare all versions.
func (t *Table[F]) All() iter.Seq2[string, F] {
	return func(yield func(string, F) bool) {
		for _, v := range t.variants {
			if !yield(v.name, v.fn) {
				return
			}
		}
	}
}
