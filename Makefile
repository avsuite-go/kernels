# GOEXPERIMENT=simd enables Go's vector package. Without it, the packages have only the assembly code and plain Go code.
export GOEXPERIMENT ?= simd
export CGO_ENABLED ?= 0
# "make test ASM=0" removes the assembly code.
ifeq ($(ASM),0)
export GOFLAGS += -tags=purego
endif

# "make test M=base" uses only one module.
ifdef M
PACKAGES := ./$(M)/...
else
PACKAGES := $(shell go list -m -f '{{.Dir}}/...')
endif
# The modules with kernels.
KERNELS := ./base/... ./dav1d/... ./ffmpeg/... ./magick/...

.PHONY: build test test-wasm bench check

build:
	go build $(PACKAGES)

test:
	go vet $(PACKAGES)
	go test $(PACKAGES)

# Test the kernels as WebAssembly. This needs Node.js.
test-wasm:
	GOOS=js GOARCH=wasm go test -exec $(CURDIR)/scripts/wasm-exec.sh $(KERNELS)

bench:
	go test -run '^$$' -bench . $(PACKAGES)

# Check the format, the rules for modules, and the instructions that the compiler makes.
check:
	test -z "$$(gofmt -l . | tee /dev/stderr)"
	go run ./tools/cmd/modcheck
	go tool fused $(KERNELS)
	go tool avx2 ./base/... ./dav1d/... ./ffmpeg/...
# The program avx2 cannot assemble files that include go_asm.h, thus it examines only the vector code of this module.
	GOFLAGS=-tags=purego go tool avx2 ./magick/...
