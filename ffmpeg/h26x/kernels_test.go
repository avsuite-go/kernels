// Tests for the vector code of the HEVC and VVC decoders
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

package h26x

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/avsuite-go/kernels/base/kerneltest"
)

// These are the numbers of values in a row of the test pictures and of the predicted blocks.
const (
	kernelStride = 256
	partStride   = 144
)

// randomPredicted returns a block with values that a filter can make.
//
// Parameters:
//   - random: the source of the numbers.
func randomPredicted(random *rand.Rand) Block[int16] {
	block, most := make([]int16, partStride*128), []int{100, 1 << 13, 1 << 15}[random.IntN(3)]
	for i := range block {
		block[i] = int16(random.IntN(2*most) - most)
	}
	return Block[int16]{block, partStride}
}

// testFilters are the filters for the tests: some from HEVC, and the largest factors of VVC.
var testFilters = [][8]int8{
	{-1, 4, -10, 58, 17, -5, 1, 0}, {-1, 4, -11, 40, 40, -11, 4, -1}, {0, 1, -5, 17, 58, -10, 4, -1}, {0, 3, 9, 20, 20, 9, 3, 0},
	{0, 0, -2, 58, 10, -2, 0, 0}, {0, 0, -4, 36, 36, -4, 0, 0}, {0, 0, 0, 63, 1, 0, 0, 0},
}

// randomFilter returns a filter, or nil.
//
// Parameters:
//   - random: the source of the numbers.
func randomFilter(random *rand.Rand) *[8]int8 {
	if random.IntN(3) == 0 {
		return nil
	}
	return &testFilters[random.IntN(len(testFilters))]
}

// testKernels compares the vector code for a type of samples with the plain code.
//
// Parameters:
//   - t: the test.
//   - all: the versions.
//   - depths: the numbers of bits in a sample.
func testKernels[P Sample](t *testing.T, all func(func(string, Kernels[P]) bool), depths []uint) {
	plain := plainKernels[P]()
	for name, k := range all {
		random := rand.New(rand.NewPCG(1, 2))
		for i := range 1000 {
			depth := depths[i%len(depths)]
			most := 1<<depth - 1
			// check calls a function of the two versions with the same samples.
			check := func(what string, call func(k *Kernels[P], pix []P)) {
				t.Helper()
				got := kerneltest.Samples[P](random, kernelStride*72, most)
				want := slices.Clone(got)
				call(&k, got)
				if call(&plain, want); !slices.Equal(got, want) {
					t.Fatalf("%s, %s, %d bits: the samples are different", name, what, depth)
				}
			}
			at := random.IntN(7)*kernelStride + random.IntN(64)
			width, height := 2+2*random.IntN(64), 1+random.IntN(64)

			// The end of the input is sometimes the end of the block.
			src := Block[P]{kerneltest.Samples[P](random, kernelStride*(height+7)+width+8+random.IntN(2)*64, most), kernelStride}
			filterX, filterY := randomFilter(random), randomFilter(random)
			got, want, rows := make([]int16, partStride*128), make([]int16, partStride*128), make([]int16, partStride*(128+MarginBefore+MarginAfter))
			k.Interpolate(Block[int16]{got, partStride}, src, width, height, filterX, filterY, depth, rows)
			plain.Interpolate(Block[int16]{want, partStride}, src, width, height, filterX, filterY, depth, rows)
			for y := range height {
				if start := y * partStride; !slices.Equal(got[start:start+width], want[start:start+width]) {
					t.Fatalf("%s, %dx%d, %d bits: row %d of the prediction is different", name, width, height, depth, y)
				}
			}

			a, b := randomPredicted(random), randomPredicted(random)
			check("round", func(k *Kernels[P], pix []P) {
				k.Round(Block[P]{pix[at:], kernelStride}, a, width, height, 14-depth, int32(most))
			})
			check("average", func(k *Kernels[P], pix []P) {
				k.Average(Block[P]{pix[at:], kernelStride}, a, b, width, height, 15-depth, int32(most))
			})
			w := Weights{First: int32(random.IntN(384) - 128), Second: int32(random.IntN(384) - 128), Shift: uint(1 + random.IntN(14))}
			w.Offset = int32(random.IntN(256<<w.Shift) - 128<<w.Shift)
			check("weights", func(k *Kernels[P], pix []P) {
				k.MixWeighted(Block[P]{pix[at:], kernelStride}, a, b, width, height, w, int32(most))
			})

			var bands [32]int16
			first := random.IntN(32)
			for i := range 4 {
				bands[(first+i)&31] = int16(random.IntN(63)-31) << (min(depth, 10) - 8)
			}
			values := [5]int16{bands[first], bands[(first+1)&31], 0, bands[(first+2)&31], bands[(first+3)&31]}
			check("offset of bands", func(k *Kernels[P], pix []P) {
				k.OffsetBands(Block[P]{pix[at:], kernelStride}, src, width, height, &bands, depth)
			})
			step := []int{-1, -kernelStride, -kernelStride - 1, -kernelStride + 1}[random.IntN(4)]
			check("offset of edges", func(k *Kernels[P], pix []P) {
				k.OffsetEdges(Block[P]{pix[at:], kernelStride}, src, width, height, step, &values, int32(most))
			})
		}
	}
}

// TestKernels compares the vector code with the plain code.
func TestKernels(t *testing.T) {
	testKernels(t, byteKernels.All(), []uint{8})
	testKernels(t, wordKernels.All(), []uint{9, 10, 12})
}

// benchmarkKernels measures the speed of all versions for a type of samples.
//
// Parameters:
//   - b: the benchmark.
//   - all: the versions.
//   - depth: the number of bits in a sample.
func benchmarkKernels[P Sample](b *testing.B, all func(func(string, Kernels[P]) bool), depth uint) {
	random := rand.New(rand.NewPCG(1, 2))
	most := 1<<depth - 1
	src := Block[P]{kerneltest.Samples[P](random, kernelStride*80, most), kernelStride}
	dst := Block[P]{make([]P, kernelStride*80), kernelStride}
	parts, rows := randomPredicted(random), make([]int16, partStride*80)
	luma, chroma := &testFilters[1], &testFilters[4]
	bands, values := [32]int16{4: 1, 5: 2, 6: 3, 7: 4}, [5]int16{2, 1, 0, -1, -2}
	for name, k := range all {
		for _, c := range []struct {
			what string
			call func()
		}{
			{"copy 64x64", func() { k.Interpolate(parts, src, 64, 64, nil, nil, depth, rows) }},
			{"filter rows 64x64", func() { k.Interpolate(parts, src, 64, 64, luma, nil, depth, rows) }},
			{"filter columns 64x64", func() { k.Interpolate(parts, src, 64, 64, nil, luma, depth, rows) }},
			{"filter both 64x64", func() { k.Interpolate(parts, src, 64, 64, luma, luma, depth, rows) }},
			{"filter both 8x8", func() { k.Interpolate(parts, src, 8, 8, luma, luma, depth, rows) }},
			{"filter chroma 8x8", func() { k.Interpolate(parts, src, 8, 8, chroma, chroma, depth, rows) }},
			{"round 16x16", func() { k.Round(dst, parts, 16, 16, 14-depth, int32(most)) }},
			{"average 16x16", func() { k.Average(dst, parts, parts, 16, 16, 15-depth, int32(most)) }},
			{"weights 16x16", func() { k.MixWeighted(dst, parts, parts, 16, 16, Weights{60, 70, 1 << 13, 13}, int32(most)) }},
			{"offset of bands 64x64", func() { k.OffsetBands(dst, src, 64, 64, &bands, depth) }},
			{"offset of edges 64x64", func() { k.OffsetEdges(dst, src, 64, 64, -1, &values, int32(most)) }},
		} {
			b.Run(c.what+"/"+name, func(b *testing.B) {
				for b.Loop() {
					c.call()
				}
			})
		}
	}
}

// BenchmarkKernels measures the speed of all versions.
func BenchmarkKernels(b *testing.B) {
	b.Run("8 bits", func(b *testing.B) { benchmarkKernels(b, byteKernels.All(), 8) })
	b.Run("10 bits", func(b *testing.B) { benchmarkKernels(b, wordKernels.All(), 10) })
}
