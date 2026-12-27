// Assembly code for the HEVC and VVC decoders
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

//go:build !purego && (amd64 || arm64)

package h26x

import (
	"unsafe"

	"github.com/avsuite-go/kernels/base/cpu"
	"github.com/avsuite-go/kernels/dav1d/mocomp"
)

// addAssembly adds the assembly code to the tables of functions.
func addAssembly() {
	byteOthers, wordOthers = byteKernels.Best, wordKernels.Best
	bytes, words := byteOthers, wordOthers
	bytes.Interpolate, words.Interpolate = interpolateAsm[uint8], interpolateAsm[uint16]
	bytes.Round, words.Round = roundAsm[uint8], roundAsm[uint16]
	bytes.Average, words.Average = averageAsm[uint8], averageAsm[uint16]
	byteKernels.Add("asm", bytes, cpu.HasAssembly())
	wordKernels.Add("asm", words, cpu.HasAssembly())
}

// The functions without assembly. The assembly code uses them for sizes that it does not support.
var (
	byteOthers Kernels[uint8]
	wordOthers Kernels[uint16]
)

// othersOf returns the functions without assembly for a type of samples.
func othersOf[P Sample]() *Kernels[P] {
	if k, ok := any(&byteOthers).(*Kernels[P]); ok {
		return k
	}
	return any(&wordOthers).(*Kernels[P])
}

// interpolateAsm is an [interpolateFunc] with assembly.
//
// Parameters: refer to interpolateFunc.
func interpolateAsm[P Sample](dst Block[int16], src Block[P], width, height int, filterX, filterY *[8]int8, depth uint, rows []int16) {
	var isDone bool
	if unsafe.Sizeof(P(0)) == 1 {
		pix := unsafe.Slice((*uint8)(unsafe.Pointer(unsafe.SliceData(src.Pix))), len(src.Pix))
		isDone = applyFilters(dst, pix, src.Stride, width, height, filterX, filterY, depth, rows)
	} else {
		pix := unsafe.Slice((*int16)(unsafe.Pointer(unsafe.SliceData(src.Pix))), len(src.Pix))
		isDone = applyFilters(dst, pix, src.Stride, width, height, filterX, filterY, depth, rows)
	}
	if !isDone {
		othersOf[P]().Interpolate(dst, src, width, height, filterX, filterY, depth, rows)
	}
}

// applyFilters filters a block. It returns false if there is no filter, or if the assembly code does not support the block.
//
// Parameters:
//   - src, stride: the samples and the distance between two rows.
//   - dst, width, height, filterX, filterY, depth, rows: refer to [interpolateFunc].
func applyFilters[P uint8 | int16](dst Block[int16], src []P, stride, width, height int, filterX, filterY *[8]int8, depth uint, rows []int16) bool {
	b := mocomp.Block[P]{Dst: dst.Pix, DstStride: dst.Stride, SrcStride: stride, Step: 1, Width: width, Height: height}
	switch {
	case filterX == nil && filterY == nil:
		return false
	case filterY == nil:
		b.Src = src[MarginBefore*stride:]
		f := mocomp.NewFilter(filterX, 0, depth-8)
		return mocomp.Apply(&b, &f)
	case filterX == nil:
		b.Src, b.Step = src[MarginBefore:], stride
		f := mocomp.NewFilter(filterY, 0, depth-8)
		return mocomp.Apply(&b, &f)
	}
	b.Dst, b.Src, b.Height = rows, src, height+MarginBefore+MarginAfter
	across, down := mocomp.NewFilter(filterX, 0, depth-8), mocomp.NewFilter(filterY, 0, 6)
	return mocomp.Apply(&b, &across) && mocomp.Apply(&mocomp.Block[int16]{
		Dst: dst.Pix, DstStride: dst.Stride, Src: rows, SrcStride: dst.Stride, Step: dst.Stride, Width: width, Height: height,
	}, &down)
}

// noPrediction is a prediction without an effect on an average.
var noPrediction [144 * 130]int16

// roundAsm is [roundBlock] with assembly.
//
// Parameters: refer to roundBlock.
func roundAsm[P Sample](dst Block[P], src Block[int16], width, height int, shift uint, most int32) {
	if !addPredictions(dst, src, Block[int16]{noPrediction[:], src.Stride}, width, height, shift, most) {
		othersOf[P]().Round(dst, src, width, height, shift, most)
	}
}

// averageAsm is [averageBlocks] with assembly.
//
// Parameters: refer to averageBlocks.
func averageAsm[P Sample](dst Block[P], a, b Block[int16], width, height int, shift uint, most int32) {
	if !addPredictions(dst, a, b, width, height, shift, most) {
		othersOf[P]().Average(dst, a, b, width, height, shift, most)
	}
}

// addPredictions calculates the sum of two predictions and rounds it. It returns false if the assembly code does not support the size.
//
// Parameters: refer to [averageBlocks].
func addPredictions[P Sample](dst Block[P], a, b Block[int16], width, height int, shift uint, most int32) bool {
	return mocomp.Average(&mocomp.Pair[P]{
		Dst: dst.Pix, DstStride: dst.Stride, First: a.Pix, Second: b.Pix, Stride: a.Stride, Width: width, Height: height,
		Round: 1 << shift >> 1, Shift: shift, Most: most,
	})
}
