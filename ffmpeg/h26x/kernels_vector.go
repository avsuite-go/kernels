// Vector code for the HEVC and VVC decoders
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

//go:build goexperiment.simd && (amd64 || arm64 || wasm)

package h26x

import (
	_ "simd/archsimd" // The compiler can then inline the methods of the vectors.
	"unsafe"

	"github.com/avsuite-go/kernels/base/vec"
	"github.com/avsuite-go/kernels/ffmpeg/pixelvec"
)

func init() {
	hasAVX2 := vec.HasAVX2()
	byteKernels.Add(vec.NameAVX2, Kernels[uint8]{
		interpolateBytesAVX2, roundBytesAVX2, averageBytesAVX2, mixWeightedAVX2[uint8], offsetByteBandsAVX2, offsetByteEdgesAVX2,
	}, hasAVX2)
	wordKernels.Add(vec.NameAVX2, Kernels[uint16]{
		interpolateWordsAVX2, roundWordsAVX2, averageWordsAVX2, mixWeightedAVX2[uint16], offsetWordBandsAVX2, offsetWordEdgesAVX2,
	}, hasAVX2)
	addAssembly() // This is last, because the assembly code is the fastest.
}

// CanRead tells if an area has complete vectors in all rows.
//
// Parameters:
//   - a: the area.
//   - width: the number of samples from the start of a row to the end of the last vector.
//   - height: the number of rows.
func CanRead[P Sample](a Block[P], width, height int) bool {
	return len(a.Pix) >= (height-1)*a.Stride+width
}

// rounding changes the sum of predicted blocks to samples. The multiplication removes the low bits.
type rounding struct{ half, factor vec.Int16x16 }

// newRounding prepares the vectors.
//
// Parameters:
//   - shift: the number of low bits that are not necessary, from 2 to 15.
func newRounding(shift uint) rounding {
	return rounding{vec.BroadcastInt16x16(1 << shift >> 1), vec.BroadcastInt16x16(1 << (16 - shift))}
}

// apply calculates the values.
//
// Parameters:
//   - v: the sums.
func (r *rounding) apply(v vec.Int16x16) vec.Int16x16 {
	return v.AddSaturated(r.half).MulHigh(r.factor)
}

// roundBytesAVX2 is [roundBlock] with vectors.
//
// Parameters: refer to roundBlock.
func roundBytesAVX2(dst Block[uint8], src Block[int16], width, height int, shift uint, _ int32) {
	r := newRounding(shift)
	for y := range height {
		out, in := dst.Pix[y*dst.Stride:], src.Pix[y*src.Stride:]
		for x := 0; x < width; x += 16 {
			pixelvec.StoreFewBytes(out[x:], pixelvec.LimitToBytes(r.apply(vec.LoadInt16x16(in[x:]))), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// roundWordsAVX2 is [roundBlock] with vectors.
//
// Parameters: refer to roundBlock.
func roundWordsAVX2(dst Block[uint16], src Block[int16], width, height int, shift uint, most int32) {
	r, limit := newRounding(shift), vec.BroadcastInt16x16(int16(most))
	for y := range height {
		out, in := dst.Pix[y*dst.Stride:], src.Pix[y*src.Stride:]
		for x := 0; x < width; x += 16 {
			pixelvec.StoreWords(out[x:], pixelvec.LimitWords(r.apply(vec.LoadInt16x16(in[x:])), limit), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// averageBytesAVX2 is [averageBlocks] with vectors.
//
// Parameters: refer to averageBlocks.
func averageBytesAVX2(dst Block[uint8], a, b Block[int16], width, height int, shift uint, _ int32) {
	r := newRounding(shift)
	for y := range height {
		out, first, second := dst.Pix[y*dst.Stride:], a.Pix[y*a.Stride:], b.Pix[y*b.Stride:]
		for x := 0; x < width; x += 16 {
			sum := vec.LoadInt16x16(first[x:]).AddSaturated(vec.LoadInt16x16(second[x:]))
			pixelvec.StoreFewBytes(out[x:], pixelvec.LimitToBytes(r.apply(sum)), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// averageWordsAVX2 is [averageBlocks] with vectors.
//
// Parameters: refer to averageBlocks.
func averageWordsAVX2(dst Block[uint16], a, b Block[int16], width, height int, shift uint, most int32) {
	r, limit := newRounding(shift), vec.BroadcastInt16x16(int16(most))
	for y := range height {
		out, first, second := dst.Pix[y*dst.Stride:], a.Pix[y*a.Stride:], b.Pix[y*b.Stride:]
		for x := 0; x < width; x += 16 {
			sum := vec.LoadInt16x16(first[x:]).AddSaturated(vec.LoadInt16x16(second[x:]))
			pixelvec.StoreWords(out[x:], pixelvec.LimitWords(r.apply(sum), limit), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// StoreSamples limits values to the range of a sample and writes them.
//
// Parameters:
//   - dst: the output.
//   - v: the values.
//   - limit: the largest value of a sample.
//   - width: the number of samples. If it is larger than 16, the function writes 16 samples.
func StoreSamples[P Sample](dst []P, v, limit vec.Int16x16, width int) {
	first := unsafe.Pointer(unsafe.SliceData(dst))
	if unsafe.Sizeof(P(0)) == 1 {
		pixelvec.StoreFewBytes(unsafe.Slice((*uint8)(first), len(dst)), pixelvec.LimitToBytes(v), width)
	} else {
		pixelvec.StoreWords(unsafe.Slice((*uint16)(first), len(dst)), pixelvec.LimitWords(v, limit), width)
	}
}

// mixWeightedAVX2 is [mixWeighted] with vectors.
//
// Parameters: refer to mixWeighted.
func mixWeightedAVX2[P Sample](dst Block[P], a, b Block[int16], width, height int, w Weights, most int32) {
	factors := vec.BroadcastInt32x8(pixelvec.JoinFactors(int16(w.First), int16(w.Second))).AsInt16x16()
	offset, unused, limit := vec.BroadcastInt32x8(w.Offset), vec.BroadcastUint32x8(uint32(w.Shift)), vec.BroadcastInt16x16(int16(most))
	for y := range height {
		out, first, second := dst.Pix[y*dst.Stride:], a.Pix[y*a.Stride:], b.Pix[y*b.Stride:]
		for x := 0; x < width; x += 16 {
			v, other := vec.LoadInt16x16(first[x:]), vec.LoadInt16x16(second[x:])
			low := v.InterleaveLoGrouped(other).DotProductPairs(factors).Add(offset).ShiftRight(unused)
			high := v.InterleaveHiGrouped(other).DotProductPairs(factors).Add(offset).ShiftRight(unused)
			StoreSamples(out[x:], low.SaturateToInt16ConcatGrouped(high), limit, width-x)
		}
	}
	vec.ClearUpperHalves()
}

// LoadSamples reads 16 samples.
//
// Parameters:
//   - src: the samples.
func LoadSamples[P Sample](src []P) vec.Int16x16 {
	first := unsafe.Pointer(unsafe.SliceData(src))
	if unsafe.Sizeof(P(0)) == 1 {
		return vec.LoadUint8x16(unsafe.Slice((*uint8)(first), len(src))).ExtendToUint16().BitsToInt16()
	}
	return vec.LoadUint16x16(unsafe.Slice((*uint16)(first), len(src))).BitsToInt16()
}

// RoundUp returns the width of a block in complete vectors of 16 values.
//
// Parameters:
//   - width: the width.
func RoundUp(width int) int { return (width + 15) &^ 15 }

// interpolateBytesAVX2 is an [interpolateFunc] with vectors.
//
// Parameters: refer to interpolateFunc.
func interpolateBytesAVX2(dst Block[int16], src Block[uint8], width, height int, filterX, filterY *[8]int8, depth uint, rows []int16) {
	total := height + MarginBefore + MarginAfter
	if !CanRead(src, RoundUp(width)+8, total) {
		interpolate(dst, src, width, height, filterX, filterY, depth, rows)
		return
	}
	switch {
	case filterX == nil && filterY == nil:
		for y := range height {
			in, out := src.Pix[(y+MarginBefore)*src.Stride+MarginBefore:], dst.Pix[y*dst.Stride:]
			for x := 0; x < width; x += 16 {
				vec.LoadUint8x16(in[x:]).ExtendToUint16().ShiftAllLeft(6).BitsToInt16().Store(out[x:])
			}
		}
	case filterY == nil:
		filterByteRows(dst, Block[uint8]{src.Pix[MarginBefore*src.Stride:], src.Stride}, width, height, filterX)
	case filterX == nil:
		filterByteColumns(dst, Block[uint8]{src.Pix[MarginBefore:], src.Stride}, width, height, filterY)
	default:
		filterByteRows(Block[int16]{rows, dst.Stride}, src, width, total, filterX)
		filterWords(dst, rows, dst.Stride, dst.Stride, width, height, filterY, 6)
	}
	vec.ClearUpperHalves()
}

// interpolateWordsAVX2 is an [interpolateFunc] with vectors.
//
// Parameters: refer to interpolateFunc.
func interpolateWordsAVX2(dst Block[int16], src Block[uint16], width, height int, filterX, filterY *[8]int8, depth uint, rows []int16) {
	total := height + MarginBefore + MarginAfter
	if !CanRead(src, RoundUp(width)+8, total) {
		interpolate(dst, src, width, height, filterX, filterY, depth, rows)
		return
	}
	pix := pixelvec.Signed(src.Pix)
	switch {
	case filterX == nil && filterY == nil:
		factor := vec.BroadcastInt16x16(1 << (14 - depth))
		for y := range height {
			in, out := pix[(y+MarginBefore)*src.Stride+MarginBefore:], dst.Pix[y*dst.Stride:]
			for x := 0; x < width; x += 16 {
				vec.LoadInt16x16(in[x:]).Mul(factor).Store(out[x:])
			}
		}
	case filterY == nil:
		filterWords(dst, pix[MarginBefore*src.Stride:], src.Stride, 1, width, height, filterX, depth-8)
	case filterX == nil:
		filterWords(dst, pix[MarginBefore:], src.Stride, src.Stride, width, height, filterY, depth-8)
	default:
		filterWords(Block[int16]{rows, dst.Stride}, pix, src.Stride, 1, width, total, filterX, depth-8)
		filterWords(dst, rows, dst.Stride, dst.Stride, width, height, filterY, 6)
	}
	vec.ClearUpperHalves()
}

// isShort tells if a filter uses only the four samples in the middle.
//
// Parameters:
//   - f: the filter.
func isShort(f *[8]int8) bool { return f[0]|f[1]|f[6]|f[7] == 0 }

// tapPairs returns the factors of a filter for the samples 2i and 2i+1.
//
// Parameters:
//   - f: the filter.
//   - i: the number of the pair.
func tapPairs(f *[8]int8, i int) vec.Int8x32 {
	return vec.BroadcastInt16x16(int16(f[2*i])&0xFF | int16(f[2*i+1])<<8).AsInt8x32()
}

// pairBytes has the positions of the samples 0 and 1, 1 and 2, and so on, in each half of a vector.
var pairBytes = [32]int8{
	0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8,
}

// filterByteRows applies a horizontal filter to samples of 8 bits.
//
// Parameters:
//   - dst: the output.
//   - src: the samples, from the first one that the filter uses.
//   - width, height: the size of the output.
//   - f: the filter.
func filterByteRows(dst Block[int16], src Block[uint8], width, height int, f *[8]int8) {
	f0, f1, f2, f3 := tapPairs(f, 0), tapPairs(f, 1), tapPairs(f, 2), tapPairs(f, 3)
	short := isShort(f)
	first := vec.LoadInt8x32Array(&pairBytes)
	second := first.Add(vec.BroadcastInt8x32(2))
	third := second.Add(vec.BroadcastInt8x32(2))
	fourth := third.Add(vec.BroadcastInt8x32(2))
	for y := range height {
		in, out := src.Pix[y*src.Stride:], dst.Pix[y*dst.Stride:]
		for x := 0; x < width; x += 16 {
			// Each half of the vector has the samples for 8 columns.
			v := vec.Uint8x32{}.SetLo(vec.LoadUint8x16(in[x:])).SetHi(vec.LoadUint8x16(in[x+8:]))
			sum := v.PermuteOrZeroGrouped(second).DotProductPairsSaturated(f1)
			sum = sum.Add(v.PermuteOrZeroGrouped(third).DotProductPairsSaturated(f2))
			if !short {
				sum = sum.Add(v.PermuteOrZeroGrouped(first).DotProductPairsSaturated(f0))
				sum = sum.Add(v.PermuteOrZeroGrouped(fourth).DotProductPairsSaturated(f3))
			}
			sum.Store(out[x:])
		}
	}
}

// joinHalves has the positions that take one byte of each half of a small vector in turn.
var joinHalves = [32]int8{
	0, 8, 1, 9, 2, 10, 3, 11, 4, 12, 5, 13, 6, 14, 7, 15, 0, 8, 1, 9, 2, 10, 3, 11, 4, 12, 5, 13, 6, 14, 7, 15,
}

// filterByteColumns applies a vertical filter to samples of 8 bits. Each pair of rows is for some rows of the output.
//
// Parameters:
//   - dst, width, height, f: refer to [filterByteRows].
//   - src: the samples, from the first row that the filter uses.
func filterByteColumns(dst Block[int16], src Block[uint8], width, height int, f *[8]int8) {
	f0, f1, f2, f3 := tapPairs(f, 0), tapPairs(f, 1), tapPairs(f, 2), tapPairs(f, 3)
	short := isShort(f)
	order := vec.LoadInt8x32Array(&joinHalves)
	for x := 0; x < width; x += 16 {
		// pair joins row y and the subsequent row. It loads each row two times, because a copy of a small vector between registers is
		// slow while the large vectors are in use.
		pair := func(y int) vec.Uint8x32 {
			first := vec.LoadUint8x16(src.Pix[y*src.Stride+x:]).AsUint64x2()
			second := vec.LoadUint8x16(src.Pix[(y+1)*src.Stride+x:]).AsUint64x2()
			v := vec.Uint64x4{}.SetLo(first.InterleaveLo(second)).SetHi(first.InterleaveHi(second))
			return v.AsUint8x32().PermuteOrZeroGrouped(order)
		}
		if short {
			p2, p3 := pair(2), pair(3)
			for y := range height {
				p4 := pair(y + 4)
				sum := p2.DotProductPairsSaturated(f1).Add(p4.DotProductPairsSaturated(f2))
				sum.Store(dst.Pix[y*dst.Stride+x:])
				p2, p3 = p3, p4
			}
			continue
		}
		p0, p1, p2, p3, p4, p5 := pair(0), pair(1), pair(2), pair(3), pair(4), pair(5)
		for y := range height {
			p6 := pair(y + 6)
			sum := p0.DotProductPairsSaturated(f0).Add(p2.DotProductPairsSaturated(f1))
			sum = sum.Add(p4.DotProductPairsSaturated(f2)).Add(p6.DotProductPairsSaturated(f3))
			sum.Store(dst.Pix[y*dst.Stride+x:])
			p0, p1, p2, p3, p4, p5 = p1, p2, p3, p4, p5, p6
		}
	}
}

// wordPairs returns the factors of a filter for the values 2i and 2i+1.
//
// Parameters:
//   - f, i: refer to [tapPairs].
func wordPairs(f *[8]int8, i int) vec.Int16x16 {
	return vec.BroadcastInt32x8(pixelvec.JoinFactors(int16(f[2*i]), int16(f[2*i+1]))).AsInt16x16()
}

// filterWords applies a filter to values of 16 bits.
//
// Parameters:
//   - dst, width, height, f: refer to [filterByteRows].
//   - src: the values, from the first one that the filter uses.
//   - stride: the distance between two rows of src.
//   - step: the distance between two values for the filter.
//   - shift: the number of low bits that are not necessary.
func filterWords(dst Block[int16], src []int16, stride, step, width, height int, f *[8]int8, shift uint) {
	f0, f1, f2, f3 := wordPairs(f, 0), wordPairs(f, 1), wordPairs(f, 2), wordPairs(f, 3)
	unused := vec.BroadcastUint32x8(uint32(shift))
	short := isShort(f)
	for y := range height {
		out := dst.Pix[y*dst.Stride:]
		for x := 0; x < width; x += 16 {
			at := y*stride + x
			a, b := vec.LoadInt16x16(src[at+2*step:]), vec.LoadInt16x16(src[at+3*step:])
			low, high := a.InterleaveLoGrouped(b).DotProductPairs(f1), a.InterleaveHiGrouped(b).DotProductPairs(f1)
			a, b = vec.LoadInt16x16(src[at+4*step:]), vec.LoadInt16x16(src[at+5*step:])
			low, high = low.Add(a.InterleaveLoGrouped(b).DotProductPairs(f2)), high.Add(a.InterleaveHiGrouped(b).DotProductPairs(f2))
			if !short {
				a, b = vec.LoadInt16x16(src[at:]), vec.LoadInt16x16(src[at+step:])
				low, high = low.Add(a.InterleaveLoGrouped(b).DotProductPairs(f0)), high.Add(a.InterleaveHiGrouped(b).DotProductPairs(f0))
				a, b = vec.LoadInt16x16(src[at+6*step:]), vec.LoadInt16x16(src[at+7*step:])
				low, high = low.Add(a.InterleaveLoGrouped(b).DotProductPairs(f3)), high.Add(a.InterleaveHiGrouped(b).DotProductPairs(f3))
			}
			low.ShiftRight(unused).SaturateToInt16ConcatGrouped(high.ShiftRight(unused)).Store(out[x:])
		}
	}
}

// byteTable makes a table for a lookup in each half of a vector.
//
// Parameters:
//   - values: a maximum of 16 values.
func byteTable(values []int16) vec.Uint8x32 {
	var table [32]uint8
	for i, v := range values {
		table[i], table[16+i] = uint8(v), uint8(v)
	}
	return vec.LoadUint8x32Array(&table)
}

// addToBytes adds values with a sign to samples.
//
// Parameters:
//   - v: the samples.
//   - change: the values.
func addToBytes(v, change vec.Uint8x32) vec.Uint8x32 {
	// A sample without its half range is a number with a sign. Then the result has the correct limits.
	middle := vec.BroadcastUint8x32(128)
	return v.Xor(middle).BitsToInt8().AddSaturated(change.BitsToInt8()).ToBits().Xor(middle)
}

// offsetByteBandsAVX2 is [offsetBands] with vectors.
//
// Parameters: refer to offsetBands.
func offsetByteBandsAVX2(dst, src Block[uint8], width, height int, bands *[32]int16, depth uint) {
	if !CanRead(src, (width+31)&^31, height) {
		offsetBands(dst, src, width, height, bands, depth)
		return
	}
	lower, upper := byteTable(bands[:16]), byteTable(bands[16:])
	// An index with the highest bit gives zero.
	addLower, subUpper := vec.BroadcastUint8x32(0x70), vec.BroadcastUint8x32(16)
	bits := vec.BroadcastUint8x32(31)
	for y := range height {
		out, in := dst.Pix[y*dst.Stride:], src.Pix[y*src.Stride:]
		for x := 0; x < width; x += 32 {
			v := vec.LoadUint8x32(in[x:])
			band := v.AsUint16x16().ShiftAllRight(3).AsUint8x32().And(bits)
			change := lower.PermuteOrZeroGrouped(band.Add(addLower).BitsToInt8())
			change = change.Or(upper.PermuteOrZeroGrouped(band.Sub(subUpper).BitsToInt8()))
			pixelvec.StoreBytes(out[x:], addToBytes(v, change), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// offsetByteEdgesAVX2 is [offsetEdges] with vectors.
//
// Parameters: refer to offsetEdges.
func offsetByteEdgesAVX2(dst, src Block[uint8], width, height, step int, values *[5]int16, most int32) {
	if !CanRead(src, (width+31)&^31+2, height+2) {
		offsetEdges(dst, src, width, height, step, values, most)
		return
	}
	table, two := byteTable(values[:]), vec.BroadcastUint8x32(2)
	for y := range height {
		start := (y+1)*src.Stride + 1
		out, in, first, second := dst.Pix[y*dst.Stride:], src.Pix[start:], src.Pix[start+step:], src.Pix[start-step:]
		for x := 0; x < width; x += 32 {
			v := vec.LoadUint8x32(in[x:])
			a, b := vec.LoadUint8x32(first[x:]), vec.LoadUint8x32(second[x:])
			// A mask is -1, thus the difference of two masks is 1 if the sample is larger, and -1 if it is smaller.
			kind := two.Add(isSame(v.Min(a), v)).Sub(isSame(v.Max(a), v)).Add(isSame(v.Min(b), v)).Sub(isSame(v.Max(b), v))
			pixelvec.StoreBytes(out[x:], addToBytes(v, table.PermuteOrZeroGrouped(kind.BitsToInt8())), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// isSame returns a mask that shows which bytes are the same.
//
// Parameters:
//   - a, b: the vectors.
func isSame(a, b vec.Uint8x32) vec.Uint8x32 { return a.Equal(b).ToInt8x32().ToBits() }

// offsetWordBandsAVX2 is [offsetBands] with vectors.
//
// Parameters: refer to offsetBands.
func offsetWordBandsAVX2(dst, src Block[uint16], width, height int, bands *[32]int16, depth uint) {
	if !CanRead(src, RoundUp(width), height) {
		offsetBands(dst, src, width, height, bands, depth)
		return
	}
	lower, upper := byteTable(bands[:16]), byteTable(bands[16:])
	// The lower byte of each index has the highest bit, thus the result is in the upper byte.
	addLower, addUpper := vec.BroadcastUint16x16(0x7080), vec.BroadcastUint16x16(0xF080)
	factor, most := vec.BroadcastUint16x16(1<<(21-depth)), vec.BroadcastInt16x16(1<<depth-1)
	for y := range height {
		out, in := dst.Pix[y*dst.Stride:], src.Pix[y*src.Stride:]
		for x := 0; x < width; x += 16 {
			v := vec.LoadUint16x16(in[x:])
			band := v.MulHigh(factor).ShiftAllLeft(8)
			change := lower.PermuteOrZeroGrouped(band.Add(addLower).AsInt8x32())
			change = change.Or(upper.PermuteOrZeroGrouped(band.Add(addUpper).AsInt8x32()))
			pixelvec.StoreWords(out[x:], pixelvec.LimitWords(v.BitsToInt16().Add(change.AsInt16x16().ShiftAllRight(8)), most), width-x)
		}
	}
	vec.ClearUpperHalves()
}

// offsetWordEdgesAVX2 is [offsetEdges] with vectors.
//
// Parameters: refer to offsetEdges.
func offsetWordEdgesAVX2(dst, src Block[uint16], width, height, step int, values *[5]int16, most int32) {
	if !CanRead(src, RoundUp(width)+2, height+2) {
		offsetEdges(dst, src, width, height, step, values, most)
		return
	}
	table, two, limit := byteTable(values[:]), vec.BroadcastInt16x16(2), vec.BroadcastInt16x16(int16(most))
	upperByte := vec.BroadcastInt16x16(0x80)
	for y := range height {
		start := (y+1)*src.Stride + 1
		out, in, first, second := dst.Pix[y*dst.Stride:], pixelvec.Signed(src.Pix[start:]), pixelvec.Signed(src.Pix[start+step:]), pixelvec.Signed(src.Pix[start-step:])
		for x := 0; x < width; x += 16 {
			v := vec.LoadInt16x16(in[x:])
			a, b := vec.LoadInt16x16(first[x:]), vec.LoadInt16x16(second[x:])
			kind := two.Add(a.Greater(v).ToInt16x16()).Sub(v.Greater(a).ToInt16x16())
			kind = kind.Add(b.Greater(v).ToInt16x16()).Sub(v.Greater(b).ToInt16x16())
			change := table.PermuteOrZeroGrouped(kind.ShiftAllLeft(8).Or(upperByte).AsInt8x32()).AsInt16x16().ShiftAllRight(8)
			pixelvec.StoreWords(out[x:], pixelvec.LimitWords(v.Add(change), limit), width-x)
		}
	}
	vec.ClearUpperHalves()
}
