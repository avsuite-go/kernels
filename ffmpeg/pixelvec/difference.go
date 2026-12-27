// difference of two rows
//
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

// Ported to Go from libavfilter/scene_sad.c and libavfilter/psnr.c in FFmpeg 9.1.

package pixelvec

import (
	"unsafe"

	"github.com/avsuite-go/kernels/base/kernel"
)

// sumByteDifferences is the function [sumDifferences] for bytes.
var sumByteDifferences = kernel.New(sumDifferences[uint8])

// sumWordDifferences is the function [sumDifferences] for values with 16 bits.
var sumWordDifferences = kernel.New(sumDifferences[uint16])

// sumByteSquares is the function [sumSquares] for bytes.
var sumByteSquares = kernel.New(sumSquares[uint8])

// sumWordSquares is the function [sumSquares] for values with at most 15 bits.
var sumWordSquares = kernel.New(sumSquares[uint16])

// SumDifferences adds the absolute differences between two rows.
//
// Parameters:
//   - a, b: the rows. Their lengths must be equal.
//   - depth: the number of bits in a value. It must not be larger than 16.
func SumDifferences(a, b []byte, depth int) uint64 {
	if depth > 8 {
		return sumWordDifferences.Best(words(a), words(b))
	}
	return sumByteDifferences.Best(a, b)
}

// sumDifferences is [SumDifferences] for one type of values.
//
// Parameters:
//   - a, b: the rows.
func sumDifferences[T uint8 | uint16](a, b []T) (sum uint64) {
	b = b[:len(a)]
	for i, v := range a {
		sum += uint64(max(v, b[i]) - min(v, b[i]))
	}
	return sum
}

// SumSquares adds the squared differences between two rows.
//
// Parameters:
//   - a, b: the rows. Their lengths must be equal.
//   - depth: the number of bits in a value. It must not be larger than 16.
func SumSquares(a, b []byte, depth int) uint64 {
	if depth > 15 {
		return sumSquares(words(a), words(b))
	}
	if depth > 8 {
		return sumWordSquares.Best(words(a), words(b))
	}
	return sumByteSquares.Best(a, b)
}

// sumSquares is [SumSquares] for one type of values.
//
// Parameters:
//   - a, b: the rows.
func sumSquares[T uint8 | uint16](a, b []T) (sum uint64) {
	b = b[:len(a)]
	for i, v := range a {
		difference := int64(v) - int64(b[i])
		sum += uint64(difference * difference)
	}
	return sum
}

// words gives access to the memory of a row as values with 16 bits, in the byte order of the machine.
//
// Parameters:
//   - row: the bytes. The function ignores an incomplete value at the end.
func words(row []byte) []uint16 {
	if len(row) < 2 {
		return nil
	}
	return unsafe.Slice((*uint16)(unsafe.Pointer(unsafe.SliceData(row))), len(row)/2)
}
