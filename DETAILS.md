# Technical details

## Modules

One repository contains one Go module for each licence. The file `go.work` connects them.

| Package | Contents |
| --- | --- |
| `base/vec` | One set of vector types for amd64, arm64 and WebAssembly |
| `base/kernel` | Tables that hold the versions of a function and select the fastest one |
| `base/cpu` | Tells if the processor can use the assembly code |
| `base/kerneltest` | Compares and measures the versions of a function |
| `dav1d/mocomp` | Interpolation and average of blocks, in assembly for amd64 and arm64. Programs without assembly code do not use it |
| `ffmpeg/audiodsp` | Windows, sums, products and adaptive filters for groups of audio samples |
| `ffmpeg/blocks` | Transforms, movement, filters and differences of 8x8 and 16x16 blocks of pixels |
| `ffmpeg/h26x` | Interpolation, weighted prediction and sample adaptive offset of HEVC and VVC |
| `ffmpeg/lpcdsp` | The hot functions of linear prediction for lossless audio |
| `ffmpeg/pixelvec` | Access to blocks of pixels with vectors, and the differences between rows |
| `magick/rows` | Weighted sums of rows, and layers with transparency |
| `tools` | Programs for development and CI |

Obey these rules. The program `modcheck` makes sure of the first four in CI:

- A module must not use cgo.
- A module can import only the modules that its licence permits. The table `permitted` in `modcheck` has them.
- A module has a `LICENSE` file, and `LICENSING.md` has a link to it.
- A module has a `README.md` file for users. Put the technical information on this page.
- A package must not contain a type of a program, such as a video frame. Use slices, distances and numbers as parameters.

The kernels that use the private types of one decoder, such as those for H.264, VP9 and AV1, are in ffmpeg-go.

## Use a kernel

A hot function is a table. Call the function in the field `Best`:

```go
import "github.com/avsuite-go/kernels/ffmpeg/audiodsp"

audiodsp.Scale.Best(output, input, 0.5) // output = input · 0.5
```

The init functions fill the tables. Do not call a kernel from an init function or from the initial value of a variable in a package that the kernel imports. After the start of the program, the tables are safe for concurrent use.

## Acceleration levels

| Level | When the program has it |
| --- | --- |
| Assembly | Always, on amd64 and arm64. The build tag `purego` removes it |
| Go vector package | If the build uses `GOEXPERIMENT=simd`, on amd64, arm64 and WebAssembly. The Makefile and CI set this variable |
| Plain Go | Always |

On amd64, the first two levels need a processor with AVX2. Not all functions have assembly.

Go 1.27 enables its vector package only when `GOEXPERIMENT=simd` is set. A module cannot set this variable for the programs that import it. Set it in the build command of the program, or one time with `go env -w GOEXPERIMENT=simd`.

## Write a kernel

1. Write the plain Go function first, and put it in a table with `kernel.New`.
2. Write the vector function in a file `*_vector.go` with the build constraint `goexperiment.simd && (amd64 || arm64 || wasm)`. Use the types of `base/vec`. Add it to the table from an `init` function with `Add`.
3. If the vector code is too slow, write assembly. Add it with `AddAssembly`. It then stays the best version, in all sequences of the init functions.
4. Compare the versions in a test, with the method `All` of the table or with `base/kerneltest`.

```go
// Sum adds the numbers in a slice.
var Sum = kernel.New(sum)

func init() { Sum.Add(vec.NameAVX2, sumVector, vec.HasAVX2()) }
```

Obey these rules for vector code:

- One file of each package that uses `base/vec` must have a blank import of `simd/archsimd`. Without it, the compiler does not inline the methods, and the vector code is much slower. `kerneltest.CheckImports` finds packages without it.
- At the end of a function that uses 256-bit vectors, call `vec.ClearUpperHalves`. If it uses the package `simd`, call `kernel.FinishVectors`. Without this, the subsequent operations are very slow on amd64.
- Use a broadcast of zero, and not an empty vector such as `vec.Uint8x16{}`. Go makes an empty vector with an SSE instruction.
- If a function with 256-bit vectors returns a number, put the calculation in an inner function with `//go:noinline`. If you do not, the compiler can move vector instructions after `ClearUpperHalves`.
- Convert each floating-point product explicitly, such as `float64(a*b) + c`. If you do not, the result on arm64 has a different last bit.

Obey these rules for assembly:

- Use the constraint `!purego` for `*_asm_amd64.s` and `*_asm_arm64.s`, and `!purego && (amd64 || arm64)` for `*_asm.go`.
- Examine the sizes in Go before the call. The assembly does not examine them.
- Get the support of the processor from `cpu.HasAssembly`. Do not use `base/vec`, because builds without `GOEXPERIMENT=simd` also contain the assembly.
- On amd64, end each function with `VZEROUPPER`.

## Vector types

On amd64, the types of `base/vec` are the types of `simd/archsimd`. On arm64 and WebAssembly, a type with 256 bits contains two vectors with 128 bits. The methods have the names and the results of the amd64 methods.

Two results are different on amd64. `ConvertToInt32` gives the smallest integer on amd64 if a number is too large, and the nearest integer on the other processors. If a value is not a number, `Max` and `Min` give one of their two values on amd64, and always the second one on the other processors.

If a method is not available for arm64 or WebAssembly, add it to `vec_arm64.go` and `vec_wasm.go`.

## Build and test

Install the Go version that `go.work` gives. Then use these commands:

| Command | Function |
| --- | --- |
| `make build` | Build all modules |
| `make test` | Examine and test all modules |
| `make test-wasm` | Test the kernels as WebAssembly in Node.js |
| `make bench` | Run the benchmarks |
| `make check` | Check the format, the rules for modules and the instructions |

Add `M=base` to use only one module, and `ASM=0` to remove the assembly code. Set `GOEXPERIMENT=` to remove the vector code.

`make check` also runs two programs of ffmpeg-go. `avx2` finds AVX-512 instructions in AVX2 code, and `fused` finds floating-point operations that round differently on arm64.

## Release a version

Each module has its own tags, such as `base/v0.1.0`. Go keeps a published version for all time, so do not move a tag.

Before the first tag, `go get` gives a version that has the date and the commit. The `go.mod` files of the other modules use such versions. After you change `base` or `dav1d` and merge, set the new version in the modules that need it.

To make a release:

1. Tag `base` and then `dav1d`.
2. Set these versions in the `go.mod` files of the other modules, and run `GOWORK=off go mod tidy` in each one.
3. Merge this change, and then tag `ffmpeg` and `magick`.

## CI

- A pull request tests only the changed packages and the packages that import them. The program `affected` finds them. A change of a workflow or of the Go version tests all modules.
- A merge to main tests all modules, and also builds them for Windows and macOS.
- Each test runs on x86-64 and ARM64 processors with three builds: the default, without assembly, and without vector code. One job also tests the kernels as WebAssembly.
- CI keeps the compiled Go packages in a cache. Each module has its own cache.
