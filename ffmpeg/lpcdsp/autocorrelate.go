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

// Ported to Go from libavcodec/lpc.c in FFmpeg 9.1.

// Package lpcdsp has the hot functions of linear prediction, which lossless audio encoders use. It does not select the filters.
package lpcdsp

import "github.com/avsuite-go/kernels/base/kernel"

// Margin is the number of zeros that must come before the samples for [Autocorrelate].
const Margin = 64

// Autocorrelate multiplies a signal by itself at several distances and adds the products. Each sum starts at 1. The parameters are:
//   - dst: the sums for the distances 0, 1, 2 and so on. The maximum is 48 sums.
//   - padded: [Margin] zeros and then the samples.
var Autocorrelate = kernel.New(autocorrelate)

// autocorrelate is the plain version of [Autocorrelate].
func autocorrelate(dst, padded []float64) {
	for lag := range dst {
		sum := 1.0
		late := padded[Margin:]
		early := padded[Margin-lag:][:len(late)]
		for i, v := range late {
			sum += float64(v * early[i])
		}
		dst[lag] = sum
	}
}
