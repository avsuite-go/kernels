// dav1d, assembly code for the prediction from other pictures
// Copyright © 2018-2021, VideoLAN and dav1d authors
// Copyright © 2018-2021, Two Orioles, LLC
// The file dav1d/LICENSE has the licence.


//go:build !purego

#include "textflag.h"

// The macros for the filters use these registers: R8 is the sample for the next tap, R4 is the distance between two taps.
// V16 to V23 have the taps, V24 to V27 have the sums, V30 is the number for the round operation, V31 is the shift.

// BYTES_16 multiplies 16 samples with a tap and adds the products to the sums.
#define BYTES_16(tap) \
	VLD1.P (R8)(R4), [V0.B16]    \
	VUXTL V0.B8, V1.H8           \
	VUXTL2 V0.B16, V2.H8         \
	VMLA V1.H8, tap.H8, V24.H8   \
	VMLA V2.H8, tap.H8, V25.H8

// BYTES_8 is BYTES_16 for 8 samples.
#define BYTES_8(tap) \
	VLD1.P (R8)(R4), [V0.B8]     \
	VUXTL V0.B8, V1.H8           \
	VMLA V1.H8, tap.H8, V24.H8

// WORDS_16 multiplies 16 values with a tap and adds the products to the sums.
#define WORDS_16(tap) \
	VLD1 (R8), [V0.H8, V1.H8]    \
	ADD  R4, R8                  \
	VSMLAL V0.H4, tap.H4, V24.S4  \
	VSMLAL2 V0.H8, tap.H8, V25.S4 \
	VSMLAL V1.H4, tap.H4, V26.S4  \
	VSMLAL2 V1.H8, tap.H8, V27.S4

// WORDS_8 is WORDS_16 for 8 values.
#define WORDS_8(tap) \
	VLD1.P (R8)(R4), [V0.H8]     \
	VSMLAL V0.H4, tap.H4, V24.S4  \
	VSMLAL2 V0.H8, tap.H8, V25.S4

// The next macros write the output of one step.
#define END_BYTES_16 \
	VSSHL V31.H8, V24.H8, V24.H8 \
	VSSHL V31.H8, V25.H8, V25.H8 \
	VST1.P [V24.H8, V25.H8], 32(R10)
#define END_BYTES_8 \
	VSSHL V31.H8, V24.H8, V24.H8 \
	VST1.P [V24.H8], 16(R10)
#define END_WORDS_16 \
	VSSHL V31.S4, V24.S4, V24.S4 \
	VSSHL V31.S4, V25.S4, V25.S4 \
	VSSHL V31.S4, V26.S4, V26.S4 \
	VSSHL V31.S4, V27.S4, V27.S4 \
	VSQXTN V24.S4, V24.H4        \
	VSQXTN2 V25.S4, V24.H8       \
	VSQXTN V26.S4, V25.H4        \
	VSQXTN2 V27.S4, V25.H8       \
	VST1.P [V24.H8, V25.H8], 32(R10)
#define END_WORDS_8 \
	VSSHL V31.S4, V24.S4, V24.S4 \
	VSSHL V31.S4, V25.S4, V25.S4 \
	VSQXTN V24.S4, V24.H4        \
	VSQXTN2 V25.S4, V24.H8       \
	VST1.P [V24.H8], 16(R10)

// ROWS filters all rows. The number sampleBytes is the size of the samples of one step, and columns is its number of columns.
#define ROWS(row, column, sum, ONE, END, sampleBytes, columns) \
row:                       \
	MOVD R2, R9            \
	MOVD R0, R10           \
	MOVD R5, R11           \
column:                    \
	MOVD R9, R8            \
	VMOV V30.B16, V24.B16  \
	VMOV V30.B16, V25.B16  \
	VMOV V30.B16, V26.B16  \
	VMOV V30.B16, V27.B16  \
	ONE(V16)               \
	ONE(V17)               \
	ONE(V18)               \
	ONE(V19)               \
	CMP  $3, R12           \
	BLT  sum               \
	ONE(V20)               \
	ONE(V21)               \
	CMP  $3, R12           \
	BEQ  sum               \
	ONE(V22)               \
	ONE(V23)               \
sum:                       \
	END                    \
	ADD  $sampleBytes, R9  \
	SUBS $columns, R11     \
	BGT  column            \
	ADD  R3, R2            \
	ADD  R1, R0            \
	SUBS $1, R6            \
	BNE  row               \
	RET

// ARGUMENTS puts the parameters and the taps in registers.
#define ARGUMENTS \
	MOVD dst+0(FP), R0       \
	MOVD stride+8(FP), R1    \
	MOVD src+16(FP), R2      \
	MOVD from+24(FP), R3     \
	MOVD step+32(FP), R4     \
	MOVD width+40(FP), R5    \
	MOVD height+48(FP), R6   \
	MOVD f+56(FP), R7        \
	VLD1 (R7), [V0.H8]       \
	MOVD 16(R7), R12         \
	MOVW 24(R7), R13         \
	MOVD 32(R7), R14         \
	NEG  R14, R14            \
	VDUP V0.H[0], V16.H8     \
	VDUP V0.H[1], V17.H8     \
	VDUP V0.H[2], V18.H8     \
	VDUP V0.H[3], V19.H8     \
	VDUP V0.H[4], V20.H8     \
	VDUP V0.H[5], V21.H8     \
	VDUP V0.H[6], V22.H8     \
	VDUP V0.H[7], V23.H8

// SUM_8 adds 8 values of two predictions and the number for the round operation in V30, and moves the sum to the right.
#define SUM_8(first, second, v) \
	VSQADD second.H8, first.H8, v.H8 \
	VSQADD V30.H8, v.H8, v.H8        \
	VSSHL V31.H8, v.H8, v.H8

// LIMIT keeps the values from zero to the largest sample.
#define LIMIT(v) \
	VSMAX V28.H8, v.H8, v.H8 \
	VSMIN V29.H8, v.H8, v.H8

// func filterBytes(dst *int16, stride int, src *uint8, from, step, width, height int, f *Filter)
TEXT ·filterBytes(SB), NOSPLIT, $0-64
	ARGUMENTS
	VDUP R13, V30.H8
	VDUP R14, V31.H8
	CMP  $8, R5
	BLE  narrow
	ROWS(wideRow, wideColumn, wideSum, BYTES_16, END_BYTES_16, 16, 16)
narrow:
	ROWS(narrowRow, narrowColumn, narrowSum, BYTES_8, END_BYTES_8, 8, 8)

// func filterWords(dst *int16, stride int, src *int16, from, step, width, height int, f *Filter)
TEXT ·filterWords(SB), NOSPLIT, $0-64
	ARGUMENTS
	VDUP R13, V30.S4
	VDUP R14, V31.S4
	CMP  $8, R5
	BLE  narrow
	ROWS(wideRow, wideColumn, wideSum, WORDS_16, END_WORDS_16, 32, 16)
narrow:
	ROWS(narrowRow, narrowColumn, narrowSum, WORDS_8, END_WORDS_8, 16, 8)

// func storeBytes(dst *uint8, stride int, src *int16, from, width, height int)
TEXT ·storeBytes(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R0
	MOVD stride+8(FP), R1
	MOVD src+16(FP), R2
	MOVD from+24(FP), R3
	MOVD width+32(FP), R4
	MOVD height+40(FP), R5
	CMP  $16, R4
	BLT  narrow
row:
	MOVD R2, R6
	MOVD R0, R7
	MOVD R4, R8
column:
	VLD1.P 32(R6), [V0.H8, V1.H8]
	VSQXTUN V0.H8, V0.B8
	VSQXTUN2 V1.H8, V0.B16
	VST1.P [V0.B16], 16(R7)
	SUBS $16, R8
	BGT  column
	ADD  R3, R2
	ADD  R1, R0
	SUBS $1, R5
	BNE  row
	RET
narrow:
	CMP  $4, R4
	BLT  row2
	BEQ  row4
row8:
	VLD1.P (R2)(R3), [V0.H8]
	VSQXTUN V0.H8, V0.B8
	VST1.P [V0.B8], (R0)(R1)
	SUBS $1, R5
	BNE  row8
	RET
row4:
	VLD1.P (R2)(R3), [V0.H8]
	VSQXTUN V0.H8, V0.B8
	VST1.P V0.S[0], (R0)(R1)
	SUBS $1, R5
	BNE  row4
	RET
row2:
	VLD1.P (R2)(R3), [V0.H8]
	VSQXTUN V0.H8, V0.B8
	VST1.P V0.H[0], (R0)(R1)
	SUBS $1, R5
	BNE  row2
	RET

// func averageAsm(dst unsafe.Pointer, stride int, first, second *int16, from, width, height, size int, round, factor, most int16)
TEXT ·averageAsm(SB), NOSPLIT, $0-70
	MOVD dst+0(FP), R0
	MOVD stride+8(FP), R1
	MOVD first+16(FP), R2
	MOVD second+24(FP), R3
	MOVD from+32(FP), R4
	MOVD width+40(FP), R5
	MOVD height+48(FP), R6
	MOVD size+56(FP), R7
	MOVH round+64(FP), R8
	MOVHU factor+66(FP), R9
	MOVH most+68(FP), R10
	// The factor is 1 << (16-shift). The instruction for the shift needs a negative number to move to the right.
	RBIT R9, R9
	CLZ  R9, R9
	SUB  $16, R9
	VDUP R8, V30.H8
	VDUP R9, V31.H8
	VDUP R10, V29.H8
	VMOVI $0, V28.B16
	CMP  $16, R5
	BLT  narrow
row:
	MOVD R2, R11
	MOVD R3, R12
	MOVD R0, R13
	MOVD R5, R14
	CMP  $1, R7
	BNE  words
bytes:
	VLD1.P 32(R11), [V0.H8, V1.H8]
	VLD1.P 32(R12), [V2.H8, V3.H8]
	SUM_8(V0, V2, V0)
	SUM_8(V1, V3, V1)
	VSQXTUN V0.H8, V0.B8
	VSQXTUN2 V1.H8, V0.B16
	VST1.P [V0.B16], 16(R13)
	SUBS $16, R14
	BGT  bytes
	B    next
words:
	VLD1.P 32(R11), [V0.H8, V1.H8]
	VLD1.P 32(R12), [V2.H8, V3.H8]
	SUM_8(V0, V2, V0)
	SUM_8(V1, V3, V1)
	LIMIT(V0)
	LIMIT(V1)
	VST1.P [V0.H8, V1.H8], 32(R13)
	SUBS $16, R14
	BGT  words
next:
	ADD  R4, R2
	ADD  R4, R3
	ADD  R1, R0
	SUBS $1, R6
	BNE  row
	RET
narrow:
	CMP  $1, R7
	BNE  words8
bytes8:
	VLD1.P (R2)(R4), [V0.H8]
	VLD1.P (R3)(R4), [V2.H8]
	SUM_8(V0, V2, V0)
	VSQXTUN V0.H8, V0.B8
	VST1.P [V0.B8], (R0)(R1)
	SUBS $1, R6
	BNE  bytes8
	RET
words8:
	VLD1.P (R2)(R4), [V0.H8]
	VLD1.P (R3)(R4), [V2.H8]
	SUM_8(V0, V2, V0)
	LIMIT(V0)
	VST1.P [V0.H8], (R0)(R1)
	SUBS $1, R6
	BNE  words8
	RET
