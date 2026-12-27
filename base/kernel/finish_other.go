// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

//go:build !(goexperiment.simd && amd64)

package kernel

// FinishVectors has no effect, because this processor has no slow changes between two types of vector instructions.
func FinishVectors() {}
