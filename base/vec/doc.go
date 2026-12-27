// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

// Package vec has one set of vector types for amd64, arm64 and WebAssembly. Thus one function operates on all of them.
//
// On amd64, the types are the types of the package archsimd with 128 and 256 bits. On arm64 and WebAssembly, a type with 256 bits
// contains two vectors with 128 bits. The package is empty if the build does not use GOEXPERIMENT=simd.
//
// Go does not have a vector package for all of these operations: the package simd cannot move bytes between elements, and the
// methods of archsimd are different for each type of processor.
package vec
