// This file is part of kernels. It was a part of ffmpeg-go before.
//
// kernels is free software; you can redistribute it and/or
// modify it under the terms of the GNU Lesser General Public
// License as published by the Free Software Foundation; either
// version 2.1 of the License, or (at your option) any later version.
//
// kernels is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
// Lesser General Public License for more details.

package lpcdsp

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/avsuite-go/kernels/base/kernel"
)

// maxOrder is the largest order of the filters in these tests. It is the largest order of FLAC.
const maxOrder = 32

// signal returns a sum of two tones and noise.
//
// Parameters:
//   - n: the number of samples.
func signal(n int) []int32 {
	r := rand.New(rand.NewPCG(1, 2))
	samples := make([]int32, n)
	for i := range samples {
		t := float64(i)
		samples[i] = int32(9000*math.Sin(t/9) + 4000*math.Sin(t/3.1) + 200*r.NormFloat64())
	}
	return samples
}

// padded returns a signal with the zeros that [Autocorrelate] needs before it.
//
// Parameters:
//   - n: the number of samples.
func padded(n int) []float64 {
	out := make([]float64, Margin+n)
	for i, v := range signal(n) {
		out[Margin+i] = float64(v)
	}
	return out
}

// TestAutocorrelate compares all versions of the function.
func TestAutocorrelate(t *testing.T) {
	for _, n := range []int{1, 2, 7, 33, 192, 4096} {
		samples := padded(n)
		for lags := 1; lags <= maxOrder+1; lags++ {
			want := make([]float64, lags)
			autocorrelate(want, samples)
			for name, f := range Autocorrelate.All() {
				got := make([]float64, lags)
				if f(got, samples); !slices.Equal(got, want) {
					t.Fatalf("%s, %d samples: got %v, want %v", name, n, got, want)
				}
			}
		}
	}
}

// TestSubtract compares each version of the functions with the plain version.
func TestSubtract(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	// numbers returns random numbers with a maximum number of bits.
	numbers := func(count, bits int) []int32 {
		s := make([]int32, count)
		for i := range s {
			s[i] = int32(random.Uint32()) >> (32 - bits)
		}
		return s
	}
	compare := func(table *kernel.Table[Subtract], sampleBits int) {
		for _, count := range []int{33, 40, 47, 1001} {
			for order := range maxOrder + 1 {
				src, filter := numbers(count, sampleBits), numbers(order, 15)
				want, got := make([]int32, count), make([]int32, count)
				for name, f := range table.All() {
					f(got, src, filter, 11)
					if name == "plain" {
						copy(want, got)
					} else if !slices.Equal(got, want) {
						t.Errorf("%s: a filter of order %d for %d samples gives a different result", name, order, count)
					}
				}
			}
		}
	}
	compare(Subtract16, 16)
	compare(Subtract32, 32)
}

// BenchmarkSubtract measures each version of the functions for 4096 samples.
func BenchmarkSubtract(b *testing.B) {
	const count = 4096
	src, dst := signal(count), make([]int32, count)
	filter := slices.Repeat([]int32{1000, -900}, 4)
	for label, table := range map[string]*kernel.Table[Subtract]{"16": Subtract16, "32": Subtract32} {
		for name, f := range table.All() {
			b.Run(label+"/"+name, func(b *testing.B) {
				b.SetBytes(4 * count)
				for b.Loop() {
					f(dst, src, filter, 11)
				}
			})
		}
	}
}

func BenchmarkAutocorrelate(b *testing.B) {
	samples := padded(4096)
	dst := make([]float64, 13)
	for name, f := range Autocorrelate.All() {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				f(dst, samples)
			}
		})
	}
}
