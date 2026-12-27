// Block operations: programs without assembly code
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

//go:build goexperiment.simd && (wasm || (purego && (amd64 || arm64)))

package blocks

// addMoves does nothing, because the program has no assembly code.
func addMoves() {}

// addTransforms does nothing, because the program has no assembly code.
func addTransforms() {}
