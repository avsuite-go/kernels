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

//go:build goexperiment.simd

package lpcdsp

import (
	"simd"

	"github.com/avsuite-go/kernels/base/kernel"
)

func init() { Subtract16.Add("vector", subtract16Vector, !simd.Emulated()) }

// subtract16Vector calculates the predictions of several samples at the same time.
//
// Parameters: refer to [Subtract].
func subtract16Vector(dst, src, filter []int32, shift int) {
	order, width := len(filter), simd.BroadcastInt32s(0).Len()
	copy(dst, src[:order])
	i := order
	for ; i+2*width <= len(src); i += 2 * width {
		past := src[i-order:][:order+2*width]
		var first, second simd.Int32s
		for j, c := range filter {
			f := simd.BroadcastInt32s(c)
			p := past[order-1-j:]
			first = first.Add(simd.LoadInt32s(p).Mul(f))
			second = second.Add(simd.LoadInt32s(p[width:]).Mul(f))
		}
		now := past[order:]
		simd.LoadInt32s(now).Sub(first.ShiftAllRight(uint64(shift))).Store(dst[i:])
		simd.LoadInt32s(now[width:]).Sub(second.ShiftAllRight(uint64(shift))).Store(dst[i+width:])
	}
	kernel.FinishVectors()
	subtract16Rest(dst, src, filter, shift, i)
}

// subtract16Rest calculates the last differences.
//
// Parameters:
//   - dst, src, filter, shift: refer to [Subtract].
//   - i: the index of the first difference that is not complete.
func subtract16Rest(dst, src, filter []int32, shift, i int) {
	for ; i < len(src); i++ {
		dst[i] = src[i] - int32(predictSample(src, filter, i))>>shift
	}
}
