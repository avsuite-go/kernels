// This file is part of kernels.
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

package blocks

import (
	"math"
	"math/rand/v2"
	"testing"
)

// TestForwardFields compares the transform of two fields with its definition. The sum of the rounding errors is less than two.
func TestForwardFields(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	// basis returns a value of the cosine function with the number k. The scale makes the transform orthogonal.
	basis := func(k, at, size int) float64 {
		scale := math.Sqrt(2 / float64(size))
		if k == 0 {
			scale = math.Sqrt(1 / float64(size))
		}
		return scale * math.Cos(math.Pi*float64(k*(2*at+1))/float64(2*size))
	}
	for range 100 {
		var pixels Block
		for i := range pixels {
			pixels[i] = int16(random.IntN(256))
		}
		result := pixels
		ForwardFields(&result)
		for i, got := range result {
			row, column := i/8, i%8
			want := 0.0
			for at, v := range pixels {
				if y := at / 8; row%2 != 0 && y%2 != 0 {
					v = -v // The rows with an odd number have the differences.
				}
				want += float64(float64(v) * basis(row/2, at/16, 4) * basis(column, at%8, 8))
			}
			if want *= 8 / math.Sqrt2; math.Abs(want-float64(got)) > 2 {
				t.Fatalf("coefficient %d is %d, want %.2f", i, got, want)
			}
		}
	}
}
