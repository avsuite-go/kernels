// Block operations: assembly code to move and to compare pixels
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

// The methods are from libavcodec/aarch64/me_cmp_neon.S and hpeldsp_neon.S, and from libavcodec/qpeldsp.c in FFmpeg 9.1.

//go:build !purego

#include "textflag.h"

// The macros are before the first function, because "go vet" examines the names of the parameters in the text after a function.

// The assembler of Go does not have these instructions. The parameters are the numbers of the registers.
//
// UABAL adds the absolute differences of the first 8 bytes of n and m to the words of d, and UABAL2 those of the last 8 bytes.
#define UABAL(m, n, d) WORD $(0x2e205000 | (m)<<16 | (n)<<5 | (d))
#define UABAL2(m, n, d) WORD $(0x6e205000 | (m)<<16 | (n)<<5 | (d))
// SQSHRUN moves the words of n to the right by 5 bits, and limits them to bytes for the first or the second half of d.
#define SQSHRUN(n, d) WORD $(0x2f0b8400 | (n)<<5 | (d))
#define SQSHRUN2(n, d) WORD $(0x6f0b8400 | (n)<<5 | (d))

// The functions for half pixels have the same registers: R1 is the source, R0 is the other block, R2 is the distance between two
// rows, R3 is the number of groups, R4 is the source one row below, R5 is the source one column to the right, and R6 is the source
// one row below and one column to the right.

// GROUP16 and GROUP8 read a group of 16 pixels, and go to the next group. A group is one row, or two rows with 8 pixels.
// PUT16 and PUT8 write a group.
#define GROUP16(from, to) VLD1.P (from)(R2), [to.B16]
#define GROUP8(from, to) VLD1.P (from)(R2), to.D[0]; VLD1.P (from)(R2), to.D[1]
#define PUT16(from) VST1.P [from.B16], (R0)(R2)
#define PUT8(from) VST1.P from.D[0], (R0)(R2); VST1.P from.D[1], (R0)(R2)

// POSITION0 to POSITION3 calculate one group in V0. V6 has the value one in each byte.
#define POSITION0(group) group(R1, V0)
#define POSITION1(group) group(R1, V0); group(R5, V1); VURHADD V1.B16, V0.B16, V0.B16
#define POSITION2(group) group(R1, V0); group(R4, V1); VURHADD V1.B16, V0.B16, V0.B16
#define POSITION3(group) \
	group(R1, V0); group(R5, V1); group(R4, V2); group(R6, V3); \
	VEOR V0.B16, V1.B16, V4.B16; VEOR V2.B16, V3.B16, V5.B16; \
	VURHADD V1.B16, V0.B16, V0.B16; VURHADD V3.B16, V2.B16, V2.B16; \
	VORR V4.B16, V5.B16, V4.B16; VEOR V0.B16, V2.B16, V5.B16; \
	VAND V4.B16, V5.B16, V4.B16; VAND V6.B16, V4.B16, V4.B16; \
	VURHADD V2.B16, V0.B16, V0.B16; VSUB V4.B16, V0.B16, V0.B16

// START reads the parameters.
#define START \
	MOVD dst+0(FP), R0; MOVD src+8(FP), R1; MOVD stride+16(FP), R2; MOVD groups+24(FP), R3; \
	ADD R2, R1, R4; ADD $1, R1, R5; ADD $1, R4, R6; VMOVI $1, V6.B16

#define MOVE(position, group, put) \
	START; \
loop: \
	position(group); \
	put(V0); \
	SUBS $1, R3; \
	BNE loop; \
	RET

#define AVERAGE(position, group, put) \
	START; \
	MOVD R0, R7; \
loop: \
	position(group); \
	group(R7, V1); \
	VURHADD V1.B16, V0.B16, V0.B16; \
	put(V0); \
	SUBS $1, R3; \
	BNE loop; \
	RET

#define SAD(position, group) \
	START; \
	VMOVI $0, V7.B16; \
loop: \
	position(group); \
	group(R0, V1); \
	UABAL(1, 0, 7); \
	UABAL2(1, 0, 7); \
	SUBS $1, R3; \
	BNE loop; \
	VUADDLV V7.H8, V7; \
	FMOVS F7, R0; \
	MOVD R0, ret+32(FP); \
	RET

// The filter for quarter pixels has the factors -1, 3, -6, 20, 20, -6, 3 and -1. The macros FILTERLOW and FILTERHIGH calculate the
// first and the last 8 pixels of to from eight registers with the samples for these factors. They change V17 and V18.
#define FILTERSTART(bias) \
	MOVD bias, R9; VDUP R9, V28.H8; \
	VMOVI $20, V29.B16; VMOVI $6, V30.B16; VMOVI $3, V31.B16; \
	VUXTL V29.B8, V29.H8; VUXTL V30.B8, V30.H8; VUXTL V31.B8, V31.H8

#define FILTER(a, b, c, d, e, f, g, h, half, UXTL, UADDW) \
	UXTL d.half, V17.H8; UADDW e.half, V17.H8, V17.H8; VMUL V29.H8, V17.H8, V18.H8; \
	UXTL c.half, V17.H8; UADDW f.half, V17.H8, V17.H8; VMLS V30.H8, V17.H8, V18.H8; \
	UXTL b.half, V17.H8; UADDW g.half, V17.H8, V17.H8; VMLA V31.H8, V17.H8, V18.H8; \
	UXTL a.half, V17.H8; UADDW h.half, V17.H8, V17.H8; VSUB V17.H8, V18.H8, V18.H8; \
	VADD V28.H8, V18.H8, V18.H8
#define FILTERLOW(a, b, c, d, e, f, g, h) FILTER(a, b, c, d, e, f, g, h, B8, VUXTL, VUADDW); SQSHRUN(18, 19)
#define FILTERHIGH(a, b, c, d, e, f, g, h) FILTER(a, b, c, d, e, f, g, h, B16, VUXTL2, VUADDW2); SQSHRUN2(18, 19)

// LINE16 and LINE8 write one row of the output. The parameters are the rows of the source.
#define LINE16(a, b, c, d, e, f, g, h) \
	FILTERLOW(a, b, c, d, e, f, g, h); FILTERHIGH(a, b, c, d, e, f, g, h); VST1.P [V19.B16], 16(R0)
#define LINE8(a, b, c, d, e, f, g, h) \
	FILTERLOW(a, b, c, d, e, f, g, h); VST1.P [V19.B8], (R0)(R3)

// EXTRACT puts the samples for each factor in V0 to V7. V20 has the first samples and V21 has the samples after them.
#define EXTRACT \
	VMOV V20.B16, V0.B16; \
	VEXT $1, V21.B16, V20.B16, V1.B16; \
	VEXT $2, V21.B16, V20.B16, V2.B16; \
	VEXT $3, V21.B16, V20.B16, V3.B16; \
	VEXT $4, V21.B16, V20.B16, V4.B16; \
	VEXT $5, V21.B16, V20.B16, V5.B16; \
	VEXT $6, V21.B16, V20.B16, V6.B16; \
	VEXT $7, V21.B16, V20.B16, V7.B16

// The positions of the samples from the third one before a row to the third one after it. At the ends, the filter uses a mirror.
DATA mirror16<>+0(SB)/8, $0x0403020100000102
DATA mirror16<>+8(SB)/8, $0x0C0B0A0908070605
DATA mirror16<>+16(SB)/8, $0x0E0F10100F0E0D
DATA mirror16<>+24(SB)/8, $0
GLOBL mirror16<>(SB), RODATA|NOPTR, $32
DATA mirror8<>+0(SB)/8, $0x0403020100000102
DATA mirror8<>+8(SB)/8, $0x0006070808070605
GLOBL mirror8<>(SB), RODATA|NOPTR, $16

// AVERAGEBLOCKS calculates the average of two blocks. The parameter flip has all bits set to round down.
#define AVERAGEROWS(loop, OP, size) \
loop: \
	VLD1.P (R2)(R3), [V0.size]; \
	VLD1.P (R4)(R5), [V1.size]; \
	OP V1.size, V0.size, V0.size; \
	VST1.P [V0.size], (R0)(R1); \
	SUBS $1, R6; \
	BNE loop; \
	RET
#define AVERAGEBLOCKS(size) \
	MOVD dst+0(FP), R0; \
	MOVD dstStride+8(FP), R1; \
	MOVD a+16(FP), R2; \
	MOVD aStride+24(FP), R3; \
	MOVD b+32(FP), R4; \
	MOVD bStride+40(FP), R5; \
	MOVD height+48(FP), R6; \
	MOVD flip+56(FP), R7; \
	CBNZ R7, down; \
	AVERAGEROWS(up, VURHADD, size); \
	AVERAGEROWS(down, VUHADD, size)

TEXT ·moveAsm160(SB), NOSPLIT, $0-32
	MOVE(POSITION0, GROUP16, PUT16)

TEXT ·moveAsm161(SB), NOSPLIT, $0-32
	MOVE(POSITION1, GROUP16, PUT16)

TEXT ·moveAsm162(SB), NOSPLIT, $0-32
	MOVE(POSITION2, GROUP16, PUT16)

TEXT ·moveAsm163(SB), NOSPLIT, $0-32
	MOVE(POSITION3, GROUP16, PUT16)

TEXT ·moveAsm80(SB), NOSPLIT, $0-32
	MOVE(POSITION0, GROUP8, PUT8)

TEXT ·moveAsm81(SB), NOSPLIT, $0-32
	MOVE(POSITION1, GROUP8, PUT8)

TEXT ·moveAsm82(SB), NOSPLIT, $0-32
	MOVE(POSITION2, GROUP8, PUT8)

TEXT ·moveAsm83(SB), NOSPLIT, $0-32
	MOVE(POSITION3, GROUP8, PUT8)

TEXT ·averageAsm160(SB), NOSPLIT, $0-32
	AVERAGE(POSITION0, GROUP16, PUT16)

TEXT ·averageAsm161(SB), NOSPLIT, $0-32
	AVERAGE(POSITION1, GROUP16, PUT16)

TEXT ·averageAsm162(SB), NOSPLIT, $0-32
	AVERAGE(POSITION2, GROUP16, PUT16)

TEXT ·averageAsm163(SB), NOSPLIT, $0-32
	AVERAGE(POSITION3, GROUP16, PUT16)

TEXT ·averageAsm80(SB), NOSPLIT, $0-32
	AVERAGE(POSITION0, GROUP8, PUT8)

TEXT ·averageAsm81(SB), NOSPLIT, $0-32
	AVERAGE(POSITION1, GROUP8, PUT8)

TEXT ·averageAsm82(SB), NOSPLIT, $0-32
	AVERAGE(POSITION2, GROUP8, PUT8)

TEXT ·averageAsm83(SB), NOSPLIT, $0-32
	AVERAGE(POSITION3, GROUP8, PUT8)

TEXT ·sadAsm160(SB), NOSPLIT, $0-40
	SAD(POSITION0, GROUP16)

TEXT ·sadAsm161(SB), NOSPLIT, $0-40
	SAD(POSITION1, GROUP16)

TEXT ·sadAsm162(SB), NOSPLIT, $0-40
	SAD(POSITION2, GROUP16)

TEXT ·sadAsm163(SB), NOSPLIT, $0-40
	SAD(POSITION3, GROUP16)

TEXT ·sadAsm80(SB), NOSPLIT, $0-40
	SAD(POSITION0, GROUP8)

TEXT ·sadAsm81(SB), NOSPLIT, $0-40
	SAD(POSITION1, GROUP8)

TEXT ·sadAsm82(SB), NOSPLIT, $0-40
	SAD(POSITION2, GROUP8)

TEXT ·sadAsm83(SB), NOSPLIT, $0-40
	SAD(POSITION3, GROUP8)

// func filterRowsAsm16(dst, src unsafe.Pointer, stride, height int, order *rowOrder, round int)
TEXT ·filterRowsAsm16(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD stride+16(FP), R2
	MOVD height+24(FP), R4
	MOVD $mirror16<>(SB), R5
	VLD1 (R5), [V26.B16, V27.B16]
	FILTERSTART(round+40(FP))
	ADD  $16, R1, R6
loop:
	VLD1.P (R1)(R2), [V22.B16]
	VLD1.P (R6)(R2), V23.B[0]
	VTBL V26.B16, [V22.B16, V23.B16], V20.B16
	VTBL V27.B16, [V22.B16, V23.B16], V21.B16
	EXTRACT
	LINE16(V0, V1, V2, V3, V4, V5, V6, V7)
	SUBS $1, R4
	BNE  loop
	RET

TEXT ·filterRowsAsm8(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD stride+16(FP), R2
	MOVD $16, R3
	MOVD height+24(FP), R4
	MOVD $mirror8<>(SB), R5
	VLD1 (R5), [V26.B16]
	FILTERSTART(round+40(FP))
	ADD  $8, R1, R6
loop:
	VLD1.P (R1)(R2), [V22.B8]
	VLD1.P (R6)(R2), V22.B[8]
	VTBL V26.B16, [V22.B16], V20.B16
	EXTRACT
	LINE8(V0, V1, V2, V3, V4, V5, V6, V7)
	SUBS $1, R4
	BNE  loop
	RET

// func filterColumnsAsm16(dst, src unsafe.Pointer, stride, round int)
TEXT ·filterColumnsAsm16(SB), NOSPLIT, $0-32
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD stride+16(FP), R2
	FILTERSTART(round+24(FP))
	VLD1.P (R1)(R2), [V0.B16]
	VLD1.P (R1)(R2), [V1.B16]
	VLD1.P (R1)(R2), [V2.B16]
	VLD1.P (R1)(R2), [V3.B16]
	VLD1.P (R1)(R2), [V4.B16]
	VLD1.P (R1)(R2), [V5.B16]
	VLD1.P (R1)(R2), [V6.B16]
	VLD1.P (R1)(R2), [V7.B16]
	VLD1.P (R1)(R2), [V8.B16]
	VLD1.P (R1)(R2), [V9.B16]
	VLD1.P (R1)(R2), [V10.B16]
	VLD1.P (R1)(R2), [V11.B16]
	VLD1.P (R1)(R2), [V12.B16]
	VLD1.P (R1)(R2), [V13.B16]
	VLD1.P (R1)(R2), [V14.B16]
	VLD1.P (R1)(R2), [V15.B16]
	VLD1.P (R1)(R2), [V16.B16]
	LINE16(V2, V1, V0, V0, V1, V2, V3, V4)
	LINE16(V1, V0, V0, V1, V2, V3, V4, V5)
	LINE16(V0, V0, V1, V2, V3, V4, V5, V6)
	LINE16(V0, V1, V2, V3, V4, V5, V6, V7)
	LINE16(V1, V2, V3, V4, V5, V6, V7, V8)
	LINE16(V2, V3, V4, V5, V6, V7, V8, V9)
	LINE16(V3, V4, V5, V6, V7, V8, V9, V10)
	LINE16(V4, V5, V6, V7, V8, V9, V10, V11)
	LINE16(V5, V6, V7, V8, V9, V10, V11, V12)
	LINE16(V6, V7, V8, V9, V10, V11, V12, V13)
	LINE16(V7, V8, V9, V10, V11, V12, V13, V14)
	LINE16(V8, V9, V10, V11, V12, V13, V14, V15)
	LINE16(V9, V10, V11, V12, V13, V14, V15, V16)
	LINE16(V10, V11, V12, V13, V14, V15, V16, V16)
	LINE16(V11, V12, V13, V14, V15, V16, V16, V15)
	LINE16(V12, V13, V14, V15, V16, V16, V15, V14)
	RET

TEXT ·filterColumnsAsm8(SB), NOSPLIT, $0-32
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD stride+16(FP), R2
	MOVD $16, R3
	FILTERSTART(round+24(FP))
	VLD1.P (R1)(R2), [V0.B8]
	VLD1.P (R1)(R2), [V1.B8]
	VLD1.P (R1)(R2), [V2.B8]
	VLD1.P (R1)(R2), [V3.B8]
	VLD1.P (R1)(R2), [V4.B8]
	VLD1.P (R1)(R2), [V5.B8]
	VLD1.P (R1)(R2), [V6.B8]
	VLD1.P (R1)(R2), [V7.B8]
	VLD1.P (R1)(R2), [V8.B8]
	LINE8(V2, V1, V0, V0, V1, V2, V3, V4)
	LINE8(V1, V0, V0, V1, V2, V3, V4, V5)
	LINE8(V0, V0, V1, V2, V3, V4, V5, V6)
	LINE8(V0, V1, V2, V3, V4, V5, V6, V7)
	LINE8(V1, V2, V3, V4, V5, V6, V7, V8)
	LINE8(V2, V3, V4, V5, V6, V7, V8, V8)
	LINE8(V3, V4, V5, V6, V7, V8, V8, V7)
	LINE8(V4, V5, V6, V7, V8, V8, V7, V6)
	RET

TEXT ·averageBlocksAsm16(SB), NOSPLIT, $0-64
	AVERAGEBLOCKS(B16)

TEXT ·averageBlocksAsm8(SB), NOSPLIT, $0-64
	AVERAGEBLOCKS(B8)
