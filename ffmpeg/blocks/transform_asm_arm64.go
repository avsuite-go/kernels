// Block operations: assembly code for the transforms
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

//go:build !purego

package blocks

import "github.com/avsuite-go/kernels/base/cpu"

// forwardDCTAsm is [forwardDCT] in assembly.
//
// Parameters:
//   - b: the block.
//
//go:noescape
func forwardDCTAsm(b *Block)

// inverseDCTAsm is [inverseDCT] in assembly.
//
// Parameters:
//   - b: the block.
//
//go:noescape
func inverseDCTAsm(b *Block)

// addTransforms adds the assembly code to the tables of functions.
func addTransforms() {
	Forward.Add("asm", forwardDCTAsm, cpu.HasAssembly())
	Inverse.Add("asm", inverseDCTAsm, cpu.HasAssembly())
}
