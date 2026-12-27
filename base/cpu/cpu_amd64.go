// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

package cpu

import "golang.org/x/sys/cpu"

// HasAssembly tells if the processor has the instructions of all assembly code in these modules. These are AVX2 and BMI2.
func HasAssembly() bool { return cpu.X86.HasAVX2 && cpu.X86.HasBMI2 }
