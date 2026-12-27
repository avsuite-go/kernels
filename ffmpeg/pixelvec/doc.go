// operations on vectors of pixels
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

// Package pixelvec has the operations on vectors of pixels that many kernels have in common: it reads and writes parts of vectors,
// converts samples to bytes, transposes columns and calculates the differences between rows.
//
// Without GOEXPERIMENT=simd, the package has only the differences between rows, in plain Go code.
package pixelvec
