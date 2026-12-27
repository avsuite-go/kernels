// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

//go:build !amd64

package cpu

import "runtime"

// HasAssembly tells if the processor has the instructions of all assembly code in these modules. All arm64 processors have them.
func HasAssembly() bool { return runtime.GOARCH == "arm64" }
