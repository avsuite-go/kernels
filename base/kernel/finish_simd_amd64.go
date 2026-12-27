// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

//go:build goexperiment.simd

package kernel

import "simd/archsimd"

// FinishVectors clears the upper halves of the vector registers. If they contain data, the subsequent scalar operations are very slow.
//
// Call it at the end of each function that uses the package simd, after the last use of a vector.
func FinishVectors() {
	if archsimd.X86.AVX() {
		archsimd.ClearAVXUpperBits()
	}
}
