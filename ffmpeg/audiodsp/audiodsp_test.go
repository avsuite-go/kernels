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

package audiodsp

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/avsuite-go/kernels/base/kernel"
)

// noise makes random samples.
//
// Parameters:
//   - n: the number of samples.
func noise(n int) []float32 {
	r := rand.New(rand.NewPCG(1, uint64(n)))
	samples := make([]float32, n)
	for i := range samples {
		samples[i] = r.Float32()*2 - 1
	}
	return samples
}

// TestKernels compares the vector versions with the plain versions for different lengths.
func TestKernels(t *testing.T) {
	for _, n := range []int{4, 8, 60, 64, 128, 480} {
		last, next, window := noise(n), noise(n + 1)[1:], noise(2*n)
		want := make([]float32, 2*n)
		overlap(want, last, next, window)
		for name, f := range Overlap.All() {
			got := make([]float32, 2*n)
			f(got, last, next, window)
			if !slices.Equal(got, want) {
				t.Errorf("%s: the overlap of %d samples is different", name, n)
			}
		}
		half := window[:n]
		applyWindow(want, last, next, half)
		for name, f := range Window.All() {
			got := make([]float32, 2*n)
			f(got, last, next, half)
			if !slices.Equal(got, want) {
				t.Errorf("%s: the window of %d samples is different", name, n)
			}
		}
		scale(want, window, 0.3)
		for name, f := range Scale.All() {
			got := make([]float32, 2*n)
			f(got, window, 0.3)
			if !slices.Equal(got, want) {
				t.Errorf("%s: the scale of %d samples is different", name, n)
			}
		}
		clear(want)
		copy(want, last)
		mulAdd(want, window, 0.3)
		for name, f := range MulAdd.All() {
			got := make([]float32, 2*n)
			copy(got, last)
			f(got, window, 0.3)
			if !slices.Equal(got, want) {
				t.Errorf("%s: the sum of %d samples is different", name, n)
			}
		}
		clear(want)
		copy(want, last)
		multiply(want, window)
		for name, f := range Multiply.All() {
			got := make([]float32, 2*n)
			copy(got, last)
			if f(got, window); !slices.Equal(got, want) {
				t.Errorf("%s: the product of %d samples is different", name, n)
			}
		}
		sum, difference := slices.Clone(last), slices.Clone(next)
		butterfly(sum, difference)
		for name, f := range Butterfly.All() {
			a, b := slices.Clone(last), slices.Clone(next)
			f(a, b)
			if !slices.Equal(a, sum) || !slices.Equal(b, difference) {
				t.Errorf("%s: the butterfly of %d samples is different", name, n)
			}
		}
	}
}

// integers makes random 16-bit integers.
//
// Parameters:
//   - n: the number of integers.
//   - seed: selects the integers.
func integers(n int, seed uint64) []int16 {
	r := rand.New(rand.NewPCG(seed, uint64(n)))
	list := make([]int16, n)
	for i := range list {
		list[i] = int16(r.Uint32())
	}
	return list
}

// testAdapt compares the versions of an adaptive filter with the plain version. The numbers can become too large for their types.
//
// Parameters:
//   - table: the versions.
//   - convert: changes a random number to a sample.
func testAdapt[T int16 | int32](t *testing.T, table *kernel.Table[func(weights []int16, samples []T, steps []int16, direction int16) int32], convert func(v int16) T) {
	for _, n := range []int{0, 1, 8, 16, 32, 33, 256, 1280} {
		steps, samples := integers(n+3, 2), make([]T, n)
		for i, v := range integers(n, 1) {
			samples[i] = convert(v)
		}
		for _, direction := range []int16{-1, 0, 1} {
			want := integers(n, 3)
			sum := adapt(want, samples, steps, direction)
			for name, f := range table.All() {
				got := integers(n, 3)
				if v := f(got, samples, steps, direction); v != sum || !slices.Equal(got, want) {
					t.Errorf("%s: the filter with %d weights and the direction %d is different", name, n, direction)
				}
			}
		}
	}
}

// TestAdapt tests the functions for the two types of samples.
func TestAdapt(t *testing.T) {
	testAdapt(t, Adapt, func(v int16) int16 { return v })
	testAdapt(t, Adapt32, func(v int16) int32 { return int32(v) * 66000 })
}

// testProduct compares the versions of a function with the plain version. The sum can become too large for its type.
//
// Parameters:
//   - table: the versions.
//   - convert: changes a random number to a coefficient or to a sample.
func testProduct[T int16 | int32, S int32 | int64](
	t *testing.T, table *kernel.Table[func(taps, samples []T) S], convert func(v int16) T,
) {
	for _, n := range []int{0, 1, 4, 7, 8, 15, 16, 31, 48, 256} {
		taps, samples := make([]T, n), make([]T, n+3)
		for i, v := range integers(n, 1) {
			taps[i] = convert(v)
		}
		for i, v := range integers(n+3, 2) {
			samples[i] = convert(v)
		}
		want := product[T, S](taps, samples)
		for name, f := range table.All() {
			if got := f(taps, samples); got != want {
				t.Errorf("%s: the sum of %d products is %d, want %d", name, n, got, want)
			}
		}
	}
}

// TestProduct tests the functions for all types of samples and sums.
func TestProduct(t *testing.T) {
	testProduct(t, Product, func(v int16) int32 { return int32(v) * 66000 })
	testProduct(t, WideProduct, func(v int16) int32 { return int32(v) * 66000 })
	testProduct(t, Product16, func(v int16) int16 { return v })
}

// testMulAddFused compares all versions of a function with the plain version. The versions can round differently.
//
// Parameters:
//   - table: the versions.
//   - tolerance: the largest difference.
func testMulAddFused[T float32 | float64](t *testing.T, table *kernel.Table[func(dst, src []T, factor T)], tolerance float64) {
	random := rand.New(rand.NewPCG(1, 2))
	for _, size := range []int{0, 1, 3, 7, 8, 9, 31, 1024} {
		src := make([]T, size)
		for i := range src {
			src[i] = T(random.Float64()*2 - 1)
		}
		want := make([]T, size)
		mulAdd(want, src, 0.3)
		mulAdd(want, src, 0.7)
		for name, f := range table.All() {
			got := make([]T, size)
			f(got, src, 0.3)
			f(got, src, 0.7)
			for i, v := range got {
				if math.Abs(float64(v-want[i])) > tolerance {
					t.Fatalf("%s: sample %d of %d is %v, want %v", name, i, size, v, want[i])
				}
			}
		}
	}
}

// TestMulAddFused tests the functions for the two sample formats.
func TestMulAddFused(t *testing.T) {
	testMulAddFused(t, MulAddFused, 1e-7)
	testMulAddFused(t, MulAddFused64, 1e-15)
}

// sineWindow returns the first half of a sine window, as numbers and as integers with 31 bits after the point.
//
// Parameters:
//   - n: the length of the half.
func sineWindow(n int) (window []float32, fixed []int32) {
	window, fixed = make([]float32, n), make([]int32, n)
	for i := range window {
		v := math.Sin((float64(i) + 0.5) * math.Pi / float64(2*n))
		window[i], fixed[i] = float32(v), int32(math.Round(v*math.MaxInt32))
	}
	return window, fixed
}

// scaled changes samples to integers with 22 bits after the point.
//
// Parameters:
//   - samples: the samples.
func scaled(samples []float32) []int32 {
	out := make([]int32, len(samples))
	for i, v := range samples {
		out[i] = int32(v * (1 << 22))
	}
	return out
}

// TestIntegers compares the functions for integers with the functions for floating-point numbers.
func TestIntegers(t *testing.T) {
	const n = 128
	window, fixed := sineWindow(2 * n)
	last, next := noise(n), noise(n + 1)[1:]
	want, got16, got32 := make([]float32, 2*n), make([]int16, 2*n), make([]int32, 2*n)
	overlap(want, last, next, window)
	OverlapInt16(got16, scaled(last), scaled(next), fixed, 8)
	OverlapInt32(got32, scaled(last), scaled(next), fixed)
	for i, v := range want {
		if math.Abs(float64(got16[i])-float64(v)*(1<<14)) > 1 || math.Abs(float64(got32[i])-float64(v)*(1<<22)) > 3 {
			t.Fatalf("the overlap at %d is %d and %d, but the number is %g", i, got16[i], got32[i], v)
		}
	}
	half, fixedHalf := sineWindow(n)
	applyWindow(want, last, next, half)
	WindowInt32(got32, scaled(last), scaled(next), fixedHalf)
	for i, v := range want {
		if math.Abs(float64(got32[i])-float64(v)*(1<<22)) > 3 {
			t.Fatalf("the sample at %d is %d, but the number is %g", i, got32[i], v)
		}
	}
}

// BenchmarkKernels measures all versions.
func BenchmarkKernels(b *testing.B) {
	last, next, window, dst := noise(128), noise(129)[1:], noise(256), make([]float32, 256)
	for name, f := range Overlap.All() {
		b.Run("overlap/"+name, func(b *testing.B) {
			for b.Loop() {
				f(dst, last, next, window)
			}
		})
	}
	for name, f := range MulAdd.All() {
		b.Run("mulAdd/"+name, func(b *testing.B) {
			for b.Loop() {
				f(dst, window, 1e-9)
			}
		})
	}
	weights, samples, steps := integers(256, 1), integers(256, 2), integers(256, 3)
	for name, f := range Adapt.All() {
		b.Run("adapt/"+name, func(b *testing.B) {
			for b.Loop() {
				f(weights, samples, steps, 1)
			}
		})
	}
	for name, f := range Product16.All() {
		b.Run("product16/"+name, func(b *testing.B) {
			for b.Loop() {
				f(weights, samples)
			}
		})
	}
	large := make([]int32, len(samples))
	for name, f := range Product.All() {
		b.Run("product/"+name, func(b *testing.B) {
			for b.Loop() {
				f(large, large)
			}
		})
	}
	for name, f := range WideProduct.All() {
		for _, n := range []int{10, 32, 256} {
			b.Run(fmt.Sprintf("wideproduct/%s/%d", name, n), func(b *testing.B) {
				for b.Loop() {
					f(large[:n], large)
				}
			})
		}
	}
	for name, f := range Adapt32.All() {
		b.Run("adapt32/"+name, func(b *testing.B) {
			for b.Loop() {
				f(weights, large, steps, 1)
			}
		})
	}
}
