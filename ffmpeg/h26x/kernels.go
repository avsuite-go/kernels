// Inter prediction and sample offsets of HEVC and VVC
// Copyright (C) 2012 - 2013 Guillaume Martres
// Copyright (C) 2012 - 2013 Mickael Raulet
// Copyright (C) 2012 - 2013 Gildas Cocherel
// Copyright (C) 2012 - 2013 Wassim Hamidouche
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

// Ported to Go from libavcodec/h26x/h2656_inter_template.c and h26x/h2656_sao_template.c in FFmpeg 9.1.

// Package h26x has the functions that the decoders for HEVC and VVC have in common.
package h26x

import (
	"unsafe"

	"github.com/avsuite-go/kernels/base/kernel"
)

// Sample is the type of a sample.
type Sample interface{ ~uint8 | ~uint16 }

// Block is a rectangle of values in a plane or in a temporary buffer.
type Block[T Sample | int16] struct {
	Pix    []T // The values, from the first one of the rectangle.
	Stride int // The distance between two rows.
}

// These are the numbers of the samples that an interpolation uses before and after the position of the block.
const (
	MarginBefore = 3
	MarginAfter  = 4
)

// Kernels are the functions that use the most time. The predicted blocks have 14 bits for each sample.
type Kernels[P Sample] struct {
	Interpolate interpolateFunc[P]
	Round       func(dst Block[P], src Block[int16], width, height int, shift uint, most int32)
	Average     func(dst Block[P], a, b Block[int16], width, height int, shift uint, most int32)
	MixWeighted func(dst Block[P], a, b Block[int16], width, height int, w Weights, most int32)
	OffsetBands func(dst, src Block[P], width, height int, bands *[32]int16, depth uint)
	OffsetEdges func(dst, src Block[P], width, height, step int, values *[5]int16, most int32)
}

// plainKernels returns the functions that operate on each CPU.
func plainKernels[P Sample]() Kernels[P] {
	return Kernels[P]{interpolate[P], roundBlock[P], averageBlocks[P], mixWeighted[P], offsetBands[P], offsetEdges[P]}
}

// byteKernels has the functions for samples of 8 bits, and wordKernels has those for the other samples.
var (
	byteKernels = kernel.New(plainKernels[uint8]())
	wordKernels = kernel.New(plainKernels[uint16]())
)

// Best returns the fastest functions for a type of samples.
func Best[P Sample]() *Kernels[P] {
	if unsafe.Sizeof(P(0)) == 1 {
		return (*Kernels[P])(unsafe.Pointer(&byteKernels.Best))
	}
	return (*Kernels[P])(unsafe.Pointer(&wordKernels.Best))
}

// limit changes a number to the nearest value that is possible for a sample.
//
// Parameters:
//   - v: the number.
//   - most: the largest value of a sample.
func limit[P Sample](v, most int32) P { return P(min(max(v, 0), most)) }

// interpolateFunc calculates the samples of a block at a position between the samples of a picture.
//
// Parameters:
//   - dst: the output.
//   - src: the samples of the picture, from the first one that a filter can use.
//   - width, height: the size of the block.
//   - filterX, filterY: the factors of the filters. A filter is nil if it is not necessary.
//   - depth: the number of bits in a sample.
//   - rows: temporary memory. The distance between two rows is the same as in dst.
//
// The function can also change the values to the right of the block in dst.
type interpolateFunc[P Sample] func(dst Block[int16], src Block[P], width, height int, filterX, filterY *[8]int8, depth uint, rows []int16)

// interpolate is an [interpolateFunc].
//
// Parameters:
//   - dst, src, width, height, filterX, filterY, depth, rows: refer to [interpolateFunc].
func interpolate[P Sample](dst Block[int16], src Block[P], width, height int, filterX, filterY *[8]int8, depth uint, rows []int16) {
	shift := depth - 8
	switch {
	case filterX == nil && filterY == nil:
		for y := range height {
			in := src.Pix[(y+MarginBefore)*src.Stride+MarginBefore:][:width]
			out := dst.Pix[y*dst.Stride:][:width]
			for x, v := range in {
				out[x] = int16(v) << (14 - depth)
			}
		}
	case filterY == nil:
		for y := range height {
			FilterLine(dst.Pix[y*dst.Stride:][:width], src.Pix[(y+MarginBefore)*src.Stride:], 1, filterX, shift)
		}
	case filterX == nil:
		for y := range height {
			FilterLine(dst.Pix[y*dst.Stride:][:width], src.Pix[y*src.Stride+MarginBefore:], src.Stride, filterY, shift)
		}
	default:
		for y := range height + MarginBefore + MarginAfter {
			FilterLine(rows[y*dst.Stride:][:width], src.Pix[y*src.Stride:], 1, filterX, shift)
		}
		for y := range height {
			FilterLine(dst.Pix[y*dst.Stride:][:width], rows[y*dst.Stride:], dst.Stride, filterY, 6)
		}
	}
}

// FilterLine applies a filter to a row of samples.
//
// Parameters:
//   - dst: the output.
//   - src: the input, from the first element that the filter uses.
//   - step: the distance between two elements for the filter.
//   - factors: the filter.
//   - shift: the number of low bits that are not necessary.
func FilterLine[T Sample | int16](dst []int16, src []T, step int, factors *[8]int8, shift uint) {
	for x := range dst {
		sum := int32(0)
		for i, f := range factors {
			sum += int32(f) * int32(src[x+i*step])
		}
		dst[x] = int16(sum >> shift)
	}
}

// roundBlock changes a predicted block to samples.
//
// Parameters:
//   - dst: the output.
//   - src: the predicted block.
//   - width, height: the size of the block.
//   - shift: the number of low bits that are not necessary.
//   - most: the largest value of a sample.
func roundBlock[P Sample](dst Block[P], src Block[int16], width, height int, shift uint, most int32) {
	half := int32(1) << shift >> 1
	for y := range height {
		out := dst.Pix[y*dst.Stride:][:width]
		for x, v := range src.Pix[y*src.Stride:][:width] {
			out[x] = limit[P]((int32(v)+half)>>shift, most)
		}
	}
}

// averageBlocks calculates the mean value of two predicted blocks.
//
// Parameters:
//   - dst: the output.
//   - a, b: the predicted blocks.
//   - width, height: the size of the blocks.
//   - shift: the number of low bits that are not necessary in the sum.
//   - most: the largest value of a sample.
func averageBlocks[P Sample](dst Block[P], a, b Block[int16], width, height int, shift uint, most int32) {
	half := int32(1) << (shift - 1)
	for y := range height {
		out, other := dst.Pix[y*dst.Stride:][:width], b.Pix[y*b.Stride:][:width]
		for x, v := range a.Pix[y*a.Stride:][:width] {
			out[x] = limit[P]((int32(v)+int32(other[x])+half)>>shift, most)
		}
	}
}

// Weights are the parameters for the sum of two predicted blocks.
type Weights struct {
	First, Second int32 // The factors.
	Offset        int32 // The number that the function adds before it removes the low bits.
	Shift         uint  // The number of low bits that are not necessary.
}

// mixWeighted calculates the sum of two predicted blocks.
//
// Parameters:
//   - dst, a, b, width, height, most: refer to [averageBlocks].
//   - w: the parameters.
func mixWeighted[P Sample](dst Block[P], a, b Block[int16], width, height int, w Weights, most int32) {
	for y := range height {
		out, other := dst.Pix[y*dst.Stride:][:width], b.Pix[y*b.Stride:][:width]
		for x, v := range a.Pix[y*a.Stride:][:width] {
			out[x] = limit[P]((int32(v)*w.First+int32(other[x])*w.Second+w.Offset)>>w.Shift, most)
		}
	}
}

// offsetBands adds an offset that depends on the value of a sample.
//
// Parameters:
//   - dst: the output.
//   - src: the samples before the filter.
//   - width, height: the size of the output.
//   - bands: the offsets for the 32 parts of the range of a sample.
//   - depth: the number of bits in a sample.
func offsetBands[P Sample](dst, src Block[P], width, height int, bands *[32]int16, depth uint) {
	most := int32(1)<<depth - 1
	for y := range height {
		out, in := dst.Pix[y*dst.Stride:][:width], src.Pix[y*src.Stride:][:width]
		for x, v := range in {
			out[x] = limit[P](int32(v)+int32(bands[v>>(depth-5)&31]), most)
		}
	}
}

// offsetEdges adds an offset that depends on two adjacent samples.
//
// Parameters:
//   - dst: the output.
//   - src: the samples before the filter, from the sample at the upper left of the first output sample.
//   - width, height: the size of the output.
//   - step: the distance from a sample to the first adjacent sample. The other adjacent sample is at the opposite side.
//   - values: the offsets. The index is the number of adjacent samples that are smaller, less the number of those that are larger,
//     plus 2.
//   - most: the largest value of a sample.
func offsetEdges[P Sample](dst, src Block[P], width, height, step int, values *[5]int16, most int32) {
	for y := range height {
		start := (y+1)*src.Stride + 1
		out, in := dst.Pix[y*dst.Stride:][:width], src.Pix[start:][:width]
		a, b := src.Pix[start+step:][:width], src.Pix[start-step:][:width]
		for x, v := range in {
			kind := 2
			if v > a[x] {
				kind++
			} else if v < a[x] {
				kind--
			}
			if v > b[x] {
				kind++
			} else if v < b[x] {
				kind--
			}
			out[x] = limit[P](int32(v)+int32(values[kind]), most)
		}
	}
}
