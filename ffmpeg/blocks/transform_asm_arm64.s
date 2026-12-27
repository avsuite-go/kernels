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

// The methods are from libavcodec/aarch64/simple_idct_neon.S and fdctdsp_neon.S in FFmpeg 9.1.

//go:build !purego

#include "textflag.h"

// Each transform does the two directions with the same macro. V0 to V7 have the eight lines, with one column in each element. The
// macro calculates the first four columns and then the last four columns, because the products have 32 bits.

// TRANSPOSE_STEP is one step of TRANSPOSE for two registers.
#define TRANSPOSE_STEP(a, b, size, first, second) \
	VTRN1 b.size, a.size, first.size \
	VTRN2 b.size, a.size, second.size

// TRANSPOSE exchanges the rows and the columns. The result is in V0 to V7. The macro changes V8 to V15.
#define TRANSPOSE(a, b, c, d, e, f, g, h) \
	TRANSPOSE_STEP(a, b, H8, V8, V9)     \
	TRANSPOSE_STEP(c, d, H8, V10, V11)   \
	TRANSPOSE_STEP(e, f, H8, V12, V13)   \
	TRANSPOSE_STEP(g, h, H8, V14, V15)   \
	TRANSPOSE_STEP(V8, V10, S4, V0, V2)  \
	TRANSPOSE_STEP(V9, V11, S4, V1, V3)  \
	TRANSPOSE_STEP(V12, V14, S4, V4, V6) \
	TRANSPOSE_STEP(V13, V15, S4, V5, V7) \
	VMOV V0.B16, V8.B16                  \
	VMOV V1.B16, V9.B16                  \
	VMOV V2.B16, V10.B16                 \
	VMOV V3.B16, V11.B16                 \
	TRANSPOSE_STEP(V8, V4, D2, V0, V4)   \
	TRANSPOSE_STEP(V9, V5, D2, V1, V5)   \
	TRANSPOSE_STEP(V10, V6, D2, V2, V6)  \
	TRANSPOSE_STEP(V11, V7, D2, V3, V7)

// The next instructions multiply by one element of a register. The assembler of Go does not have them. The parameters are the numbers
// of the registers and of the element: MULTIPLY is d = n * m[i], MULTIPLY_ADD is d += n * m[i].
#define ELEMENT(m, i, n, d) (((i)&1)<<21 | (m)<<16 | ((i)>>1)<<11 | (n)<<5 | (d))
#define MULTIPLY(m, i, n, d) WORD $(0x4f808000 | ELEMENT(m, i, n, d))
#define MULTIPLY_ADD(m, i, n, d) WORD $(0x6f800000 | ELEMENT(m, i, n, d))

// The factors of the forward transform.
DATA forwardFactors<>+0(SB)/4, $4433    // fix0541
DATA forwardFactors<>+4(SB)/4, $6270    // fix0765
DATA forwardFactors<>+8(SB)/4, $-15137  // fix1847
DATA forwardFactors<>+12(SB)/4, $9633   // fix1175
DATA forwardFactors<>+16(SB)/4, $-7373  // fix0899
DATA forwardFactors<>+20(SB)/4, $-20995 // fix2562
DATA forwardFactors<>+24(SB)/4, $-16069 // fix1961
DATA forwardFactors<>+28(SB)/4, $-3196  // fix0390
DATA forwardFactors<>+32(SB)/4, $2446   // fix0298
DATA forwardFactors<>+36(SB)/4, $16819  // fix2053
DATA forwardFactors<>+40(SB)/4, $25172  // fix3072
DATA forwardFactors<>+44(SB)/4, $12299  // fix1501
GLOBL forwardFactors<>(SB), RODATA|NOPTR, $48

// SUMS calculates a+b in sum and a-b in b.
#define SUMS(a, b, sum, difference) \
	VADD b.S4, a.S4, sum.S4 \
	VSUB b.S4, a.S4, difference.S4

// FORWARD_HALF calculates four columns of the forward transform. The results are in V20 to V27. V28 has the value that rounds the
// products, SCALE changes the results without products, and shift is for the other results.
#define FORWARD_HALF(from, to, SXTL, XTN, SHRN, SCALE, shift) \
	SXTL V0.from, V8.S4            \
	SXTL V1.from, V9.S4            \
	SXTL V2.from, V10.S4           \
	SXTL V3.from, V11.S4           \
	SXTL V4.from, V12.S4           \
	SXTL V5.from, V13.S4           \
	SXTL V6.from, V14.S4           \
	SXTL V7.from, V15.S4           \
	SUMS(V8, V15, V16, V8)         \
	SUMS(V9, V14, V17, V9)         \
	SUMS(V10, V13, V18, V10)       \
	SUMS(V11, V12, V19, V11)       \
	SUMS(V16, V19, V12, V13)       \
	SUMS(V17, V18, V14, V15)       \
	SUMS(V12, V14, V16, V17)       \
	SCALE, V16.S4, V16.S4          \
	SCALE, V17.S4, V17.S4          \
	XTN V16.S4, V20.to             \
	XTN V17.S4, V24.to             \
	VADD V13.S4, V15.S4, V16.S4    \
	VMOV V28.B16, V17.B16          \
	MULTIPLY_ADD(29, 0, 16, 17)    \
	VMOV V17.B16, V18.B16          \
	MULTIPLY_ADD(29, 1, 13, 17)    \
	MULTIPLY_ADD(29, 2, 15, 18)    \
	SHRN $shift, V17.S4, V22.to    \
	SHRN $shift, V18.S4, V26.to    \
	VADD V8.S4, V11.S4, V16.S4     \
	VADD V9.S4, V10.S4, V17.S4     \
	VADD V9.S4, V11.S4, V18.S4     \
	VADD V8.S4, V10.S4, V19.S4     \
	VADD V18.S4, V19.S4, V13.S4    \
	VMOV V28.B16, V12.B16          \
	MULTIPLY_ADD(29, 3, 13, 12)    \
	VMOV V12.B16, V13.B16          \
	MULTIPLY_ADD(30, 2, 18, 13)    \
	MULTIPLY_ADD(30, 3, 19, 12)    \
	MULTIPLY(30, 0, 16, 14)        \
	MULTIPLY(30, 1, 17, 15)        \
	VADD V14.S4, V13.S4, V16.S4    \
	VADD V15.S4, V12.S4, V17.S4    \
	VADD V15.S4, V13.S4, V18.S4    \
	VADD V14.S4, V12.S4, V19.S4    \
	MULTIPLY_ADD(31, 0, 11, 16)    \
	MULTIPLY_ADD(31, 1, 10, 17)    \
	MULTIPLY_ADD(31, 2, 9, 18)     \
	MULTIPLY_ADD(31, 3, 8, 19)     \
	SHRN $shift, V16.S4, V27.to    \
	SHRN $shift, V17.S4, V25.to    \
	SHRN $shift, V18.S4, V23.to    \
	SHRN $shift, V19.S4, V21.to

// FORWARD calculates one direction of the forward transform.
#define FORWARD(SCALE, round, shift) \
	MOVD $round, R1 \
	VDUP R1, V28.S4 \
	FORWARD_HALF(H4, H4, VSXTL, VXTN, VSHRN, SCALE, shift) \
	FORWARD_HALF(H8, H8, VSXTL2, VXTN2, VSHRN2, SCALE, shift)

// The factors w1 to w7 of the inverse transform, after an empty element.
DATA inverseFactors<>+0(SB)/8, $0x4B42539F58C50000
DATA inverseFactors<>+8(SB)/8, $0x11A822A332493FFF
GLOBL inverseFactors<>(SB), RODATA|NOPTR, $16

// PRODUCTS calculates the sum of four products. Each operation adds or subtracts a product.
#define PRODUCTS(half, SMULL, OP3, OP5, OP7, f1, f3, f5, f7, to) \
	SMULL f1.half, V1.half, to.S4  \
	OP3 f3.half, V3.half, to.S4    \
	OP5 f5.half, V5.half, to.S4    \
	OP7 f7.half, V7.half, to.S4

// RESULTS calculates two lines from their even and their odd part.
#define RESULTS(even, odd, sum, first, last, to, SHRN, shift) \
	VADD odd.S4, even.S4, sum.S4   \
	VSUB odd.S4, even.S4, odd.S4   \
	SHRN $shift, sum.S4, first.to  \
	SHRN $shift, odd.S4, last.to

// INVERSE_HALF calculates four columns of the inverse transform. The results are in V16 to V23. V24 has the value that rounds them,
// and V25 to V31 have the factors. The macro uses t0 to t3 for sums.
#define INVERSE_HALF(half, SMULL, SMLAL, SMLSL, SHRN, shift, t0, t1, t2, t3) \
	SMULL V28.half, V0.half, V12.S4 \
	SMULL V28.half, V4.half, V13.S4 \
	SMULL V26.half, V2.half, V11.S4 \
	SMLAL V30.half, V6.half, V11.S4 \
	SMULL V30.half, V2.half, V15.S4 \
	SMLSL V26.half, V6.half, V15.S4 \
	VADD V24.S4, V12.S4, V12.S4     \
	SUMS(V12, V13, V8, V9)          \
	VSUB V11.S4, V8.S4, V14.S4      \
	VADD V11.S4, V8.S4, V8.S4       \
	VSUB V15.S4, V9.S4, V10.S4      \
	VADD V15.S4, V9.S4, V9.S4       \
	PRODUCTS(half, SMULL, SMLAL, SMLAL, SMLAL, V25, V27, V29, V31, V11) \
	PRODUCTS(half, SMULL, SMLSL, SMLSL, SMLSL, V27, V31, V25, V29, V12) \
	PRODUCTS(half, SMULL, SMLSL, SMLAL, SMLAL, V29, V25, V31, V27, V13) \
	PRODUCTS(half, SMULL, SMLSL, SMLAL, SMLSL, V31, V29, V27, V25, V15) \
	RESULTS(V8, V11, t0, V16, V23, half, SHRN, shift)  \
	RESULTS(V9, V12, t1, V17, V22, half, SHRN, shift)  \
	RESULTS(V10, V13, t2, V18, V21, half, SHRN, shift) \
	RESULTS(V14, V15, t3, V19, V20, half, SHRN, shift)

// INVERSE calculates one direction of the inverse transform.
#define INVERSE(round, shift) \
	MOVD $round, R1 \
	VDUP R1, V24.S4 \
	INVERSE_HALF(H4, VSMULL, VSMLAL, VSMLSL, VSHRN, shift, V16, V17, V18, V19) \
	INVERSE_HALF(H8, VSMULL2, VSMLAL2, VSMLSL2, VSHRN2, shift, V0, V1, V2, V3)

// SHIFT moves all values of two registers to the right.
#define SHIFT(count, a, b) \
	VSSHR $count, a.H8, a.H8 \
	VSSHR $count, b.H8, b.H8

// func forwardDCTAsm(b *Block)
TEXT ·forwardDCTAsm(SB), NOSPLIT, $0-8
	MOVD b+0(FP), R0
	MOVD $forwardFactors<>(SB), R1
	VLD1 (R1), [V29.S4, V30.S4, V31.S4]
	VLD1.P 64(R0), [V20.H8, V21.H8, V22.H8, V23.H8]
	VLD1 (R0), [V24.H8, V25.H8, V26.H8, V27.H8]
	SUB  $64, R0
	TRANSPOSE(V20, V21, V22, V23, V24, V25, V26, V27)
	FORWARD(VSHL $4, 0x100, 9)
	TRANSPOSE(V20, V21, V22, V23, V24, V25, V26, V27)
	FORWARD(VSRSHR $4, 0x10000, 16)
	// The products need a shift of 17 bits, but the largest shift of SHRN is 16.
	SHIFT(1, V21, V22)
	SHIFT(1, V23, V25)
	SHIFT(1, V26, V27)
	VST1.P [V20.H8, V21.H8, V22.H8, V23.H8], 64(R0)
	VST1 [V24.H8, V25.H8, V26.H8, V27.H8], (R0)
	RET

// func inverseDCTAsm(b *Block)
TEXT ·inverseDCTAsm(SB), NOSPLIT, $32-8
	MOVD b+0(FP), R0
	MOVD $inverseFactors<>(SB), R1
	VLD1 (R1), [V31.H8]
	VDUP V31.H[1], V25.H8
	VDUP V31.H[2], V26.H8
	VDUP V31.H[3], V27.H8
	VDUP V31.H[4], V28.H8
	VDUP V31.H[5], V29.H8
	VDUP V31.H[6], V30.H8
	VDUP V31.H[7], V31.H8
	VLD1.P 64(R0), [V16.H8, V17.H8, V18.H8, V19.H8]
	VLD1 (R0), [V20.H8, V21.H8, V22.H8, V23.H8]
	SUB  $64, R0
	TRANSPOSE(V16, V17, V18, V19, V20, V21, V22, V23)

	// A row that has only the first coefficient has a different result: this coefficient, multiplied by 8. The stack has these
	// results and the mask of these rows.
	VORR V1.B16, V2.B16, V8.B16
	VORR V3.B16, V4.B16, V9.B16
	VORR V5.B16, V6.B16, V10.B16
	VORR V7.B16, V8.B16, V8.B16
	VORR V9.B16, V10.B16, V9.B16
	VORR V8.B16, V9.B16, V8.B16
	VMOVI $0, V9.B16
	VCMEQ V9.H8, V8.H8, V8.H8
	VSHL $3, V0.H8, V9.H8
	MOVD $rows-32(SP), R2
	VST1 [V8.B16, V9.B16], (R2)
	INVERSE(0x400, 11)
	VLD1 (R2), [V8.B16, V9.B16]
	VBIT V8.B16, V9.B16, V16.B16
	VBIT V8.B16, V9.B16, V17.B16
	VBIT V8.B16, V9.B16, V18.B16
	VBIT V8.B16, V9.B16, V19.B16
	VBIT V8.B16, V9.B16, V20.B16
	VBIT V8.B16, V9.B16, V21.B16
	VBIT V8.B16, V9.B16, V22.B16
	VBIT V8.B16, V9.B16, V23.B16

	TRANSPOSE(V16, V17, V18, V19, V20, V21, V22, V23)
	INVERSE(0x7ffe0, 16) // The number that rounds the results is (1<<19)/w4*w4. The shift is 20 bits.
	SHIFT(4, V16, V17)
	SHIFT(4, V18, V19)
	SHIFT(4, V20, V21)
	SHIFT(4, V22, V23)
	VST1.P [V16.H8, V17.H8, V18.H8, V19.H8], 64(R0)
	VST1 [V20.H8, V21.H8, V22.H8, V23.H8], (R0)
	RET
