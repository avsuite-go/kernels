// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

// Package cpu tells which parts of the assembly code the processor can use. It operates in all builds. The package internal/vec
// has the same information for the vector code, but only if the build uses GOEXPERIMENT=simd.
package cpu
