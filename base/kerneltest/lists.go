// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

package kerneltest

import (
	"iter"
	"math/rand/v2"
	"slices"
	"testing"
)

// Number is the type of a sample or of a coefficient.
type Number interface {
	~uint8 | ~int8 | ~uint16 | ~int16 | ~int32
}

// Numbers returns random numbers.
//
// Parameters:
//   - r: the source.
//   - count: the quantity of numbers.
//   - bits: the numbers use this number of bits.
func Numbers[T Number](r *rand.Rand, count, bits int) []T {
	list := make([]T, count)
	for i := range list {
		list[i] = T(int32(r.Uint32()) >> (32 - bits))
	}
	return list
}

// CompareLists compares all versions of a function with the plain version, which is the first one.
//
// Parameters:
//   - t: the test.
//   - name: the name of the function.
//   - all: the versions.
//   - before: the contents of the result before the call.
//   - run: calls a version. The results go to dst.
func CompareLists[F any, T Number](t *testing.T, name string, all iter.Seq2[string, F], before []T, run func(f F, dst []T)) {
	t.Helper()
	var want []T
	for version, f := range all {
		got := slices.Clone(before)
		if run(f, got); want == nil {
			want = got
		} else if !slices.Equal(got, want) {
			t.Errorf("%s: the result of the version %s with %d numbers is not correct", name, version, len(before))
		}
	}
}

// Samples returns samples that are random, or that are mostly the smallest and the largest value, or that are similar.
//
// Parameters:
//   - random: the source of the numbers.
//   - size: the number of samples.
//   - most: the largest value.
func Samples[P ~uint8 | ~uint16](random *rand.Rand, size, most int) []P {
	pix, kind := make([]P, size), random.IntN(4)
	base := random.IntN(most - 15)
	for i := range pix {
		switch kind {
		case 0:
			pix[i] = P(random.IntN(most + 1))
		case 1:
			pix[i] = P(random.IntN(2) * most)
		default:
			pix[i] = P(base + random.IntN(2<<kind))
		}
	}
	return pix
}
