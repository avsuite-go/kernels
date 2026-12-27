// Copyright (c) 2012 Mans Rullgard <mans@mansr.com>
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

// Ported to Go from libavcodec/flacencdsp.c and libavcodec/lpc_template.c in FFmpeg 9.1.

package lpcdsp

import (
	"math"

	"github.com/avsuite-go/kernels/base/kernel"
)

// Subtract is a function that calculates the difference between each sample and its prediction.
//
// Parameters:
//   - dst: the function fills it. The first samples have no prediction, thus the function copies them.
//   - src: the samples. The number is the same as in dst.
//   - filter: the coefficients. The first one is for the newest sample.
//   - shift: the number of bits to remove from the sums.
type Subtract func(dst, src, filter []int32, shift int)

// These are the versions for sums of 32 and 64 bits.
var (
	Subtract16 = kernel.New[Subtract](subtract16Plain)
	Subtract32 = kernel.New[Subtract](subtract32Plain)
)

// subtract16Plain is the plain version of Subtract16.
//
// Parameters: refer to [Subtract].
func subtract16Plain(dst, src, filter []int32, shift int) {
	order := len(filter)
	copy(dst, src[:order])
	for i := order; i < len(src); i++ {
		past := src[i-order:][:order]
		sum := int32(0)
		for j, c := range filter {
			sum += c * past[len(past)-1-j]
		}
		dst[i] = src[i] - sum>>shift
	}
}

// subtract32Plain is the plain version of Subtract32.
//
// Parameters: refer to [Subtract].
func subtract32Plain(dst, src, filter []int32, shift int) {
	copy(dst, src[:len(filter)])
	for i := len(filter); i < len(src); i++ {
		sum := predictSample(src, filter, i) >> shift
		dst[i] = src[i] - int32(min(max(sum, math.MinInt32), math.MaxInt32))
	}
}

// predictSample returns the sum of the products for one sample.
//
// Parameters:
//   - src: the samples.
//   - filter: the coefficients.
//   - i: the index of the sample.
func predictSample[T int32 | int64](src []T, filter []int32, i int) int64 {
	past := src[i-len(filter):][:len(filter)]
	sum := int64(0)
	for j, c := range filter {
		sum += int64(c) * int64(past[len(past)-1-j])
	}
	return sum
}

// SubtractChecked calculates the same difference as [Subtract]. It stops and returns false if a difference is too large for
// the format.
//
// Parameters:
//   - dst, src, filter, shift: refer to [Subtract].
func SubtractChecked[T int32 | int64](dst []int32, src []T, filter []int32, shift int) bool {
	for i, v := range src[:len(filter)] {
		dst[i] = int32(v)
	}
	for i := len(filter); i < len(src); i++ {
		d := int64(src[i]) - predictSample(src, filter, i)>>shift
		if d <= math.MinInt32 || d > math.MaxInt32 {
			return false
		}
		dst[i] = int32(d)
	}
	return true
}
