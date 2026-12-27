// Copyright (c) 2026 The kernels authors
// SPDX-License-Identifier: MPL-2.0

//go:build goexperiment.simd

package vec

import "simd/archsimd"

// The types with 128 bits contain one vector of the processor, and the types with 256 bits contain two. The methods have the
// names and the results of the methods in the package archsimd for amd64.
type (
	Float32x4 struct{ v archsimd.Float32x4 }
	Float64x2 struct{ v archsimd.Float64x2 }
	Int8x16   struct{ v archsimd.Int8x16 }
	Int16x8   struct{ v archsimd.Int16x8 }
	Int32x4   struct{ v archsimd.Int32x4 }
	Int64x2   struct{ v archsimd.Int64x2 }
	Mask8x16  struct{ v archsimd.Mask8x16 }
	Mask16x8  struct{ v archsimd.Mask16x8 }
	Mask32x4  struct{ v archsimd.Mask32x4 }
	Mask64x2  struct{ v archsimd.Mask64x2 }
	Uint8x16  struct{ v archsimd.Uint8x16 }
	Uint16x8  struct{ v archsimd.Uint16x8 }
	Uint32x4  struct{ v archsimd.Uint32x4 }
	Uint64x2  struct{ v archsimd.Uint64x2 }
	Float32x8 struct{ lo, hi archsimd.Float32x4 }
	Float64x4 struct{ lo, hi archsimd.Float64x2 }
	Int8x32   struct{ lo, hi archsimd.Int8x16 }
	Int16x16  struct{ lo, hi archsimd.Int16x8 }
	Int32x8   struct{ lo, hi archsimd.Int32x4 }
	Int64x4   struct{ lo, hi archsimd.Int64x2 }
	Mask8x32  struct{ lo, hi archsimd.Mask8x16 }
	Mask16x16 struct{ lo, hi archsimd.Mask16x8 }
	Mask32x8  struct{ lo, hi archsimd.Mask32x4 }
	Mask64x4  struct{ lo, hi archsimd.Mask64x2 }
	Uint8x32  struct{ lo, hi archsimd.Uint8x16 }
	Uint16x16 struct{ lo, hi archsimd.Uint16x8 }
	Uint32x8  struct{ lo, hi archsimd.Uint32x4 }
	Uint64x4  struct{ lo, hi archsimd.Uint64x2 }
)

// These are the names of the versions of functions in the tables of the package kernel.
const (
	NameAVX  = "wasm"
	NameAVX2 = "wasm"
	NameFMA  = "fma3"
)

// HasAVX tells if the processor supports all operations with vectors of 128 bits.
func HasAVX() bool { return true }

// HasAVX2 tells if the processor supports all operations with vectors of 256 bits.
func HasAVX2() bool { return true }

// HasFMA tells if the program can use the functions that round as the FMA3 assembly code of FFmpeg does. On WebAssembly, it must not,
// because the output must agree with the C code of FFmpeg. The method MulAdd is slow.
func HasFMA() bool { return false }

// ClearUpperHalves does nothing. The processor has only one type of vector instructions.
func ClearUpperHalves() {}

var (
	laneBits  = [4]uint32{1, 2, 4, 8}                                           // One bit for each element of a mask.
	evenSigns = [4]uint32{1 << 31, 0, 1 << 31, 0}                               // The signs of the even elements.
	byteOrder = [16]uint8{0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3}       // The positions of the bytes in an element.
	allBytes  = [16]uint8{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15} // The positions of all bytes.
	// These orders put the elements with an even index before the elements with an odd index.
	wordsInOrder   = [16]uint8{0, 1, 4, 5, 8, 9, 12, 13, 2, 3, 6, 7, 10, 11, 14, 15}
	doublesInOrder = [16]uint8{0, 1, 2, 3, 8, 9, 10, 11, 4, 5, 6, 7, 12, 13, 14, 15}
)

// interleaveLoUint8x16 takes one element from x and one from y, in turn, from the lower halves.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoUint8x16(x, y archsimd.Uint8x16) archsimd.Uint8x16 {
	return x.ExtendLo8ToUint16().Or(y.ExtendLo8ToUint16().ShiftAllLeft(8)).ReshapeToUint8s()
}

// interleaveHiUint8x16 takes one element from x and one from y, in turn, from the upper halves.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiUint8x16(x, y archsimd.Uint8x16) archsimd.Uint8x16 {
	return x.ExtendHi8ToUint16().Or(y.ExtendHi8ToUint16().ShiftAllLeft(8)).ReshapeToUint8s()
}

// interleaveLoUint16x8 takes one element from x and one from y, in turn, from the lower halves.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoUint16x8(x, y archsimd.Uint16x8) archsimd.Uint16x8 {
	return x.ExtendLo4ToUint32().Or(y.ExtendLo4ToUint32().ShiftAllLeft(16)).ReshapeToUint16s()
}

// interleaveHiUint16x8 takes one element from x and one from y, in turn, from the upper halves.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiUint16x8(x, y archsimd.Uint16x8) archsimd.Uint16x8 {
	return x.ExtendHi4ToUint32().Or(y.ExtendHi4ToUint32().ShiftAllLeft(16)).ReshapeToUint16s()
}

// interleaveLoUint32x4 takes one element from x and one from y, in turn, from the lower halves.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoUint32x4(x, y archsimd.Uint32x4) archsimd.Uint32x4 {
	return x.ExtendLo2ToUint64().Or(y.ExtendLo2ToUint64().ShiftAllLeft(32)).ReshapeToUint32s()
}

// interleaveHiUint32x4 takes one element from x and one from y, in turn, from the upper halves.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiUint32x4(x, y archsimd.Uint32x4) archsimd.Uint32x4 {
	return x.ExtendHi2ToUint64().Or(y.ExtendHi2ToUint64().ShiftAllLeft(32)).ReshapeToUint32s()
}

// interleaveLoUint64x2 joins the lower halves of two vectors.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoUint64x2(x, y archsimd.Uint64x2) archsimd.Uint64x2 {
	return x.SetElem(1, y.GetElem(0))
}

// interleaveHiUint64x2 joins the upper halves of two vectors.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiUint64x2(x, y archsimd.Uint64x2) archsimd.Uint64x2 {
	return y.SetElem(0, x.GetElem(1))
}

// interleaveEvenUint32x4 takes the elements with an even index, in turn, from x and from y.
//
// Parameters:
//   - x, y: the vectors.
func interleaveEvenUint32x4(x, y archsimd.Uint32x4) archsimd.Uint32x4 {
	return x.ReshapeToUint64s().ShiftAllLeft(32).ShiftAllRight(32).Or(y.ReshapeToUint64s().ShiftAllLeft(32)).ReshapeToUint32s()
}

// interleaveOddUint32x4 takes the elements with an odd index, in turn, from x and from y.
//
// Parameters:
//   - x, y: the vectors.
func interleaveOddUint32x4(x, y archsimd.Uint32x4) archsimd.Uint32x4 {
	return x.ReshapeToUint64s().ShiftAllRight(32).Or(y.ReshapeToUint64s().ShiftAllRight(32).ShiftAllLeft(32)).ReshapeToUint32s()
}

// evenDoubleWords moves the elements 0 and 2 to the lower half.
//
// Parameters:
//   - x: the vector.
func evenDoubleWords(x archsimd.Uint32x4) archsimd.Uint32x4 {
	return lookupOrZeroUint8x16(x.ReshapeToUint8s(), archsimd.LoadUint8x16Array(&doublesInOrder)).ReshapeToUint32s()
}

// interleaveLoInt8x16 is interleaveLoUint8x16 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoInt8x16(x, y archsimd.Int8x16) archsimd.Int8x16 {
	return interleaveLoUint8x16(x.ToBits(), y.ToBits()).BitsToInt8()
}

// interleaveHiInt8x16 is interleaveHiUint8x16 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiInt8x16(x, y archsimd.Int8x16) archsimd.Int8x16 {
	return interleaveHiUint8x16(x.ToBits(), y.ToBits()).BitsToInt8()
}

// interleaveLoInt16x8 is interleaveLoUint16x8 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoInt16x8(x, y archsimd.Int16x8) archsimd.Int16x8 {
	return interleaveLoUint16x8(x.ToBits(), y.ToBits()).BitsToInt16()
}

// interleaveHiInt16x8 is interleaveHiUint16x8 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiInt16x8(x, y archsimd.Int16x8) archsimd.Int16x8 {
	return interleaveHiUint16x8(x.ToBits(), y.ToBits()).BitsToInt16()
}

// interleaveLoInt32x4 is interleaveLoUint32x4 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoInt32x4(x, y archsimd.Int32x4) archsimd.Int32x4 {
	return interleaveLoUint32x4(x.ToBits(), y.ToBits()).BitsToInt32()
}

// interleaveHiInt32x4 is interleaveHiUint32x4 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiInt32x4(x, y archsimd.Int32x4) archsimd.Int32x4 {
	return interleaveHiUint32x4(x.ToBits(), y.ToBits()).BitsToInt32()
}

// interleaveLoInt64x2 is interleaveLoUint64x2 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveLoInt64x2(x, y archsimd.Int64x2) archsimd.Int64x2 {
	return interleaveLoUint64x2(x.ToBits(), y.ToBits()).BitsToInt64()
}

// interleaveHiInt64x2 is interleaveHiUint64x2 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func interleaveHiInt64x2(x, y archsimd.Int64x2) archsimd.Int64x2 {
	return interleaveHiUint64x2(x.ToBits(), y.ToBits()).BitsToInt64()
}

// concatEvenUint16x8 returns the elements with an even index, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatEvenUint16x8(x, y archsimd.Uint16x8) archsimd.Uint16x8 {
	inTurn := x.ReshapeToUint32s().ShiftAllLeft(16).ShiftAllRight(16).Or(y.ReshapeToUint32s().ShiftAllLeft(16))
	return lookupOrZeroUint8x16(inTurn.ReshapeToUint8s(), archsimd.LoadUint8x16Array(&wordsInOrder)).ReshapeToUint16s()
}

// concatEvenInt16x8 is concatEvenUint16x8 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func concatEvenInt16x8(x, y archsimd.Int16x8) archsimd.Int16x8 {
	return concatEvenUint16x8(x.ToBits(), y.ToBits()).BitsToInt16()
}

// concatOddUint16x8 returns the elements with an odd index, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatOddUint16x8(x, y archsimd.Uint16x8) archsimd.Uint16x8 {
	inTurn := x.ReshapeToUint32s().ShiftAllRight(16).Or(y.ReshapeToUint32s().ShiftAllRight(16).ShiftAllLeft(16))
	return lookupOrZeroUint8x16(inTurn.ReshapeToUint8s(), archsimd.LoadUint8x16Array(&wordsInOrder)).ReshapeToUint16s()
}

// concatOddInt16x8 is concatOddUint16x8 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func concatOddInt16x8(x, y archsimd.Int16x8) archsimd.Int16x8 {
	return concatOddUint16x8(x.ToBits(), y.ToBits()).BitsToInt16()
}

// concatEvenUint32x4 returns the elements with an even index, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatEvenUint32x4(x, y archsimd.Uint32x4) archsimd.Uint32x4 {
	inTurn := x.ReshapeToUint64s().ShiftAllLeft(32).ShiftAllRight(32).Or(y.ReshapeToUint64s().ShiftAllLeft(32))
	return lookupOrZeroUint8x16(inTurn.ReshapeToUint8s(), archsimd.LoadUint8x16Array(&doublesInOrder)).ReshapeToUint32s()
}

// concatEvenInt32x4 is concatEvenUint32x4 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func concatEvenInt32x4(x, y archsimd.Int32x4) archsimd.Int32x4 {
	return concatEvenUint32x4(x.ToBits(), y.ToBits()).BitsToInt32()
}

// concatOddUint32x4 returns the elements with an odd index, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatOddUint32x4(x, y archsimd.Uint32x4) archsimd.Uint32x4 {
	inTurn := x.ReshapeToUint64s().ShiftAllRight(32).Or(y.ReshapeToUint64s().ShiftAllRight(32).ShiftAllLeft(32))
	return lookupOrZeroUint8x16(inTurn.ReshapeToUint8s(), archsimd.LoadUint8x16Array(&doublesInOrder)).ReshapeToUint32s()
}

// concatOddInt32x4 is concatOddUint32x4 for elements with a sign.
//
// Parameters:
//   - x, y: the vectors.
func concatOddInt32x4(x, y archsimd.Int32x4) archsimd.Int32x4 {
	return concatOddUint32x4(x.ToBits(), y.ToBits()).BitsToInt32()
}

// concatAddPairsInt16x8 adds adjacent elements, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatAddPairsInt16x8(x, y archsimd.Int16x8) archsimd.Int16x8 {
	return concatEvenInt16x8(x, y).Add(concatOddInt16x8(x, y))
}

// concatAddPairsUint16x8 adds adjacent elements, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatAddPairsUint16x8(x, y archsimd.Uint16x8) archsimd.Uint16x8 {
	return concatEvenUint16x8(x, y).Add(concatOddUint16x8(x, y))
}

// concatAddPairsInt32x4 adds adjacent elements, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatAddPairsInt32x4(x, y archsimd.Int32x4) archsimd.Int32x4 {
	return concatEvenInt32x4(x, y).Add(concatOddInt32x4(x, y))
}

// concatAddPairsFloat32x4 adds adjacent elements, first from x and then from y.
//
// Parameters:
//   - x, y: the vectors.
func concatAddPairsFloat32x4(x, y archsimd.Float32x4) archsimd.Float32x4 {
	return concatEvenUint32x4(x.ToBits(), y.ToBits()).BitsToFloat32().Add(concatOddUint32x4(x.ToBits(), y.ToBits()).BitsToFloat32())
}

// concatAddPairsFloat64x2 adds the elements of x and the elements of y.
//
// Parameters:
//   - x, y: the vectors.
func concatAddPairsFloat64x2(x, y archsimd.Float64x2) archsimd.Float64x2 {
	return x.SetElem(1, y.GetElem(0)).Add(y.SetElem(0, x.GetElem(1)))
}

// lookupOrZeroUint8x16 returns the bytes of x at the indices. An index above 15 gives zero.
//
// Parameters:
//   - x: the vector.
//   - indices: the indices.
func lookupOrZeroUint8x16(x, indices archsimd.Uint8x16) archsimd.Uint8x16 {
	return x.BitsToInt8().LookupOrZero(indices.BitsToInt8()).ToBits()
}

// concatShiftBytesRightUint8x16 joins y and x, and returns 16 bytes from a position. y has the first bytes.
//
// Parameters:
//   - x, y: the vectors.
//   - shift: the position. It is not more than 32.
func concatShiftBytesRightUint8x16(x, y archsimd.Uint8x16, shift uint64) archsimd.Uint8x16 {
	positions := archsimd.LoadUint8x16Array(&allBytes).Add(archsimd.BroadcastUint8x16(uint8(shift)))
	return lookupOrZeroUint8x16(y, positions).Or(lookupOrZeroUint8x16(x, positions.Sub(archsimd.BroadcastUint8x16(16))))
}

// lowIntegers removes the fractions of two numbers, and limits them to 32 bits. The results are the elements 0 and 2.
//
// Parameters:
//   - x: the vector.
func lowIntegers(x archsimd.Float64x2) archsimd.Int32x4 {
	// The sum has the integer in its lowest bits, because the last bit of a number from 2^52 has the value 1.
	const magic = 1<<52 + 1<<51
	limited := x.Trunc().Max(archsimd.BroadcastFloat64x2(-1 << 31)).Min(archsimd.BroadcastFloat64x2(1<<31 - 1))
	return limited.Add(archsimd.BroadcastFloat64x2(magic)).ToBits().ReshapeToUint32s().BitsToInt32()
}

// convertToFloat32Float64x2 changes two numbers to 32 bits. They become the lower half.
//
// Parameters:
//   - x: the vector.
func convertToFloat32Float64x2(x archsimd.Float64x2) archsimd.Float32x4 {
	return archsimd.Float32x4{}.SetElem(0, float32(x.GetElem(0))).SetElem(1, float32(x.GetElem(1)))
}

// convertLo2ToFloat64Float32x4 changes the first two numbers to 64 bits.
//
// Parameters:
//   - x: the vector.
func convertLo2ToFloat64Float32x4(x archsimd.Float32x4) archsimd.Float64x2 {
	return archsimd.Float64x2{}.SetElem(0, float64(x.GetElem(0))).SetElem(1, float64(x.GetElem(1)))
}

// hiToLoFloat32x4 copies the upper half to the lower half.
//
// Parameters:
//   - x: the vector.
func hiToLoFloat32x4(x archsimd.Float32x4) archsimd.Float32x4 {
	return archsimd.BroadcastUint64x2(x.ToBits().ReshapeToUint64s().GetElem(1)).ReshapeToUint32s().BitsToFloat32()
}

// hiToLoInt32x4 copies the upper half to the lower half.
//
// Parameters:
//   - x: the vector.
func hiToLoInt32x4(x archsimd.Int32x4) archsimd.Int32x4 {
	return archsimd.BroadcastUint64x2(x.ToBits().ReshapeToUint64s().GetElem(1)).ReshapeToUint32s().BitsToInt32()
}

// shiftLeftInt32x4 shifts each element by the number of bits in the same element of shift.
//
// Parameters:
//   - x: the vector.
//   - shift: the numbers of bits.
func shiftLeftInt32x4(x archsimd.Int32x4, shift archsimd.Uint32x4) archsimd.Int32x4 {
	// The processor can shift only by one number for all elements. This is the usual case.
	all, high := shift.ReshapeToUint64s().GetElem(0), shift.ReshapeToUint64s().GetElem(1)
	if all == high && uint32(all) == uint32(all>>32) {
		return x.ShiftAllLeft(uint64(uint32(all)))
	}
	return x.SetElem(0, x.GetElem(0)<<shift.GetElem(0)).SetElem(1, x.GetElem(1)<<shift.GetElem(1)).SetElem(2, x.GetElem(2)<<shift.GetElem(2)).SetElem(3, x.GetElem(3)<<shift.GetElem(3))
}

// shiftRightInt32x4 shifts each element by the number of bits in the same element of shift.
//
// Parameters:
//   - x: the vector.
//   - shift: the numbers of bits.
func shiftRightInt32x4(x archsimd.Int32x4, shift archsimd.Uint32x4) archsimd.Int32x4 {
	// The processor can shift only by one number for all elements. This is the usual case.
	all, high := shift.ReshapeToUint64s().GetElem(0), shift.ReshapeToUint64s().GetElem(1)
	if all == high && uint32(all) == uint32(all>>32) {
		return x.ShiftAllRight(uint64(uint32(all)))
	}
	return x.SetElem(0, x.GetElem(0)>>shift.GetElem(0)).SetElem(1, x.GetElem(1)>>shift.GetElem(1)).SetElem(2, x.GetElem(2)>>shift.GetElem(2)).SetElem(3, x.GetElem(3)>>shift.GetElem(3))
}

// shiftRightUint32x4 shifts each element by the number of bits in the same element of shift.
//
// Parameters:
//   - x: the vector.
//   - shift: the numbers of bits.
func shiftRightUint32x4(x archsimd.Uint32x4, shift archsimd.Uint32x4) archsimd.Uint32x4 {
	// The processor can shift only by one number for all elements. This is the usual case.
	all, high := shift.ReshapeToUint64s().GetElem(0), shift.ReshapeToUint64s().GetElem(1)
	if all == high && uint32(all) == uint32(all>>32) {
		return x.ShiftAllRight(uint64(uint32(all)))
	}
	return x.SetElem(0, x.GetElem(0)>>shift.GetElem(0)).SetElem(1, x.GetElem(1)>>shift.GetElem(1)).SetElem(2, x.GetElem(2)>>shift.GetElem(2)).SetElem(3, x.GetElem(3)>>shift.GetElem(3))
}

// shiftRightUint64x2 shifts each element by the number of bits in the same element of shift.
//
// Parameters:
//   - x: the vector.
//   - shift: the numbers of bits.
func shiftRightUint64x2(x archsimd.Uint64x2, shift archsimd.Uint64x2) archsimd.Uint64x2 {
	// The processor can shift only by one number for all elements. This is the usual case.
	all, high := shift.GetElem(0), shift.GetElem(1)
	if all == high {
		return x.ShiftAllRight(all)
	}
	return x.SetElem(0, x.GetElem(0)>>shift.GetElem(0)).SetElem(1, x.GetElem(1)>>shift.GetElem(1))
}

// joinLow joins the lower halves of two vectors.
//
// Parameters:
//   - a, b: the vectors.
func joinLow(a, b archsimd.Uint32x4) archsimd.Uint32x4 {
	return interleaveLoUint64x2(a.ReshapeToUint64s(), b.ReshapeToUint64s()).ReshapeToUint32s()
}

// bytePositions returns the positions of the bytes of four elements.
//
// Parameters:
//   - order: the four indices. Each one has four bits, and the first one has the highest bits.
//   - start: the function subtracts this from each position.
func bytePositions(order uint16, start uint8) archsimd.Uint8x16 {
	const each, first = 0x04040404, 0x03020100 // Each element has four bytes.
	// The addition of 256-start to a byte must not change the next byte. Bit 7 is always free, because the positions are small.
	below := uint64(start) * 0x0808080808080808 // For start = 16, this sets bit 7 of each byte.
	low := (uint64(order>>12)*each + first | (uint64(order>>8&15)*each+first)<<32 | below) - uint64(start)*0x0101010101010101 ^ below
	high := (uint64(order>>4&15)*each + first | (uint64(order&15)*each+first)<<32 | below) - uint64(start)*0x0101010101010101 ^ below
	return archsimd.BroadcastUint64x2(low).SetElem(1, high).ReshapeToUint8s()
}

// shuffle selects two elements of a vector and two elements of another vector.
//
// Parameters:
//   - x, y: the vectors.
//   - order: the four indices. Each one has four bits, and the first one has the highest bits. The indices 4 to 7 are for y.
func shuffle(x, y archsimd.Uint32x4, order uint16) archsimd.Uint32x4 {
	// A few instructions are sufficient for the usual orders. They are much faster than the table lookup.
	pairs := x.ReshapeToUint64s()
	switch order {
	case 0x0022:
		return interleaveEvenUint32x4(x, x)
	case 0x1133:
		return interleaveOddUint32x4(x, x)
	case 0x0101:
		return interleaveLoUint64x2(pairs, pairs).ReshapeToUint32s()
	case 0x2323:
		return interleaveHiUint64x2(pairs, pairs).ReshapeToUint32s()
	case 0x0145:
		return interleaveLoUint64x2(pairs, y.ReshapeToUint64s()).ReshapeToUint32s()
	case 0x2367:
		return interleaveHiUint64x2(pairs, y.ReshapeToUint64s()).ReshapeToUint32s()
	case 0x1032:
		return pairs.RotateAllLeft(32).ReshapeToUint32s()
	case 0x1076:
		return pairs.SetElem(1, y.ReshapeToUint64s().GetElem(1)).RotateAllLeft(32).ReshapeToUint32s()
	}
	return lookupOrZeroUint8x16(x.ReshapeToUint8s(), bytePositions(order, 0)).Or(lookupOrZeroUint8x16(y.ReshapeToUint8s(), bytePositions(order, 16))).
		ReshapeToUint32s()
}

// lookup returns the elements at the positions in two vectors.
//
// Parameters:
//   - x, y: the vectors.
//   - positions: the positions. The first element of y has the position 4.
func lookup(x, y, positions archsimd.Uint32x4) archsimd.Uint32x4 {
	// A position out of the range of a vector gives zero.
	bytes := positions.Mul(archsimd.BroadcastUint32x4(0x04040404)).ReshapeToUint8s().Add(archsimd.LoadUint8x16Array(&byteOrder))
	return lookupOrZeroUint8x16(x.ReshapeToUint8s(), bytes).Or(lookupOrZeroUint8x16(y.ReshapeToUint8s(), bytes.Sub(archsimd.BroadcastUint8x16(16)))).
		ReshapeToUint32s()
}

// permute returns eight elements of two vectors.
//
// Parameters:
//   - x, y: the vectors.
//   - indices: the positions of the elements. The first element of y has the position 4.
func permute(x, y archsimd.Uint32x4, indices Uint32x8) (low, high archsimd.Uint32x4) {
	used := archsimd.BroadcastUint32x4(7) // The other bits of an index have no effect.
	return lookup(x, y, indices.lo.And(used)), lookup(x, y, indices.hi.And(used))
}

// BroadcastFloat32x4 makes a vector with x in all elements.
func BroadcastFloat32x4(x float32) Float32x4 {
	return Float32x4{archsimd.BroadcastFloat32x4(x)}
}

// BroadcastFloat32x8 makes a vector with x in all elements.
func BroadcastFloat32x8(x float32) Float32x8 {
	v := archsimd.BroadcastFloat32x4(x)
	return Float32x8{v, v}
}

// BroadcastFloat64x2 makes a vector with x in all elements.
func BroadcastFloat64x2(x float64) Float64x2 {
	return Float64x2{archsimd.BroadcastFloat64x2(x)}
}

// BroadcastFloat64x4 makes a vector with x in all elements.
func BroadcastFloat64x4(x float64) Float64x4 {
	v := archsimd.BroadcastFloat64x2(x)
	return Float64x4{v, v}
}

// BroadcastInt16x16 makes a vector with x in all elements.
func BroadcastInt16x16(x int16) Int16x16 {
	v := archsimd.BroadcastInt16x8(x)
	return Int16x16{v, v}
}

// BroadcastInt16x8 makes a vector with x in all elements.
func BroadcastInt16x8(x int16) Int16x8 {
	return Int16x8{archsimd.BroadcastInt16x8(x)}
}

// BroadcastInt32x4 makes a vector with x in all elements.
func BroadcastInt32x4(x int32) Int32x4 {
	return Int32x4{archsimd.BroadcastInt32x4(x)}
}

// BroadcastInt32x8 makes a vector with x in all elements.
func BroadcastInt32x8(x int32) Int32x8 {
	v := archsimd.BroadcastInt32x4(x)
	return Int32x8{v, v}
}

// BroadcastInt64x2 makes a vector with x in all elements.
func BroadcastInt64x2(x int64) Int64x2 {
	return Int64x2{archsimd.BroadcastInt64x2(x)}
}

// BroadcastInt64x4 makes a vector with x in all elements.
func BroadcastInt64x4(x int64) Int64x4 {
	v := archsimd.BroadcastInt64x2(x)
	return Int64x4{v, v}
}

// BroadcastInt8x16 makes a vector with x in all elements.
func BroadcastInt8x16(x int8) Int8x16 {
	return Int8x16{archsimd.BroadcastInt8x16(x)}
}

// BroadcastInt8x32 makes a vector with x in all elements.
func BroadcastInt8x32(x int8) Int8x32 {
	v := archsimd.BroadcastInt8x16(x)
	return Int8x32{v, v}
}

// BroadcastUint16x16 makes a vector with x in all elements.
func BroadcastUint16x16(x uint16) Uint16x16 {
	v := archsimd.BroadcastUint16x8(x)
	return Uint16x16{v, v}
}

// BroadcastUint16x8 makes a vector with x in all elements.
func BroadcastUint16x8(x uint16) Uint16x8 {
	return Uint16x8{archsimd.BroadcastUint16x8(x)}
}

// BroadcastUint32x4 makes a vector with x in all elements.
func BroadcastUint32x4(x uint32) Uint32x4 {
	return Uint32x4{archsimd.BroadcastUint32x4(x)}
}

// BroadcastUint32x8 makes a vector with x in all elements.
func BroadcastUint32x8(x uint32) Uint32x8 {
	v := archsimd.BroadcastUint32x4(x)
	return Uint32x8{v, v}
}

// BroadcastUint64x2 makes a vector with x in all elements.
func BroadcastUint64x2(x uint64) Uint64x2 {
	return Uint64x2{archsimd.BroadcastUint64x2(x)}
}

// BroadcastUint64x4 makes a vector with x in all elements.
func BroadcastUint64x4(x uint64) Uint64x4 {
	v := archsimd.BroadcastUint64x2(x)
	return Uint64x4{v, v}
}

// BroadcastUint8x16 makes a vector with x in all elements.
func BroadcastUint8x16(x uint8) Uint8x16 {
	return Uint8x16{archsimd.BroadcastUint8x16(x)}
}

// BroadcastUint8x32 makes a vector with x in all elements.
func BroadcastUint8x32(x uint8) Uint8x32 {
	v := archsimd.BroadcastUint8x16(x)
	return Uint8x32{v, v}
}

// LoadFloat32x4 reads a vector from the start of a slice.
func LoadFloat32x4(s []float32) Float32x4 {
	return Float32x4{archsimd.LoadFloat32x4(s)}
}

// LoadFloat32x4Array reads a vector from an array.
func LoadFloat32x4Array(y *[4]float32) Float32x4 {
	return Float32x4{archsimd.LoadFloat32x4Array(y)}
}

// LoadFloat32x8 reads a vector from the start of a slice.
func LoadFloat32x8(s []float32) Float32x8 {
	s = s[:8]
	return Float32x8{archsimd.LoadFloat32x4(s), archsimd.LoadFloat32x4(s[4:])}
}

// LoadFloat32x8Array reads a vector from an array.
func LoadFloat32x8Array(y *[8]float32) Float32x8 {
	return Float32x8{archsimd.LoadFloat32x4(y[:]), archsimd.LoadFloat32x4(y[4:])}
}

// LoadFloat32x8Part reads a vector and the number of elements. If s is too short, the other elements are zero.
func LoadFloat32x8Part(s []float32) (Float32x8, int) {
	if len(s) >= 8 {
		return LoadFloat32x8(s), 8
	}
	var all [8]float32
	count := copy(all[:], s)
	return LoadFloat32x8Array(&all), count
}

// LoadFloat64x2 reads a vector from the start of a slice.
func LoadFloat64x2(s []float64) Float64x2 {
	return Float64x2{archsimd.LoadFloat64x2(s)}
}

// LoadFloat64x2Array reads a vector from an array.
func LoadFloat64x2Array(y *[2]float64) Float64x2 {
	return Float64x2{archsimd.LoadFloat64x2Array(y)}
}

// LoadFloat64x4 reads a vector from the start of a slice.
func LoadFloat64x4(s []float64) Float64x4 {
	s = s[:4]
	return Float64x4{archsimd.LoadFloat64x2(s), archsimd.LoadFloat64x2(s[2:])}
}

// LoadFloat64x4Array reads a vector from an array.
func LoadFloat64x4Array(y *[4]float64) Float64x4 {
	return Float64x4{archsimd.LoadFloat64x2(y[:]), archsimd.LoadFloat64x2(y[2:])}
}

// LoadFloat64x4Part reads a vector and the number of elements. If s is too short, the other elements are zero.
func LoadFloat64x4Part(s []float64) (Float64x4, int) {
	if len(s) >= 4 {
		return LoadFloat64x4(s), 4
	}
	var all [4]float64
	count := copy(all[:], s)
	return LoadFloat64x4Array(&all), count
}

// LoadInt16x16 reads a vector from the start of a slice.
func LoadInt16x16(s []int16) Int16x16 {
	s = s[:16]
	return Int16x16{archsimd.LoadInt16x8(s), archsimd.LoadInt16x8(s[8:])}
}

// LoadInt16x16Array reads a vector from an array.
func LoadInt16x16Array(y *[16]int16) Int16x16 {
	return Int16x16{archsimd.LoadInt16x8(y[:]), archsimd.LoadInt16x8(y[8:])}
}

// LoadInt16x16Part reads a vector and the number of elements. If s is too short, the other elements are zero.
func LoadInt16x16Part(s []int16) (Int16x16, int) {
	if len(s) >= 16 {
		return LoadInt16x16(s), 16
	}
	var all [16]int16
	count := copy(all[:], s)
	return LoadInt16x16Array(&all), count
}

// LoadInt16x8 reads a vector from the start of a slice.
func LoadInt16x8(s []int16) Int16x8 {
	return Int16x8{archsimd.LoadInt16x8(s)}
}

// LoadInt16x8Array reads a vector from an array.
func LoadInt16x8Array(y *[8]int16) Int16x8 {
	return Int16x8{archsimd.LoadInt16x8Array(y)}
}

// LoadInt32x4 reads a vector from the start of a slice.
func LoadInt32x4(s []int32) Int32x4 {
	return Int32x4{archsimd.LoadInt32x4(s)}
}

// LoadInt32x4Array reads a vector from an array.
func LoadInt32x4Array(y *[4]int32) Int32x4 {
	return Int32x4{archsimd.LoadInt32x4Array(y)}
}

// LoadInt32x8 reads a vector from the start of a slice.
func LoadInt32x8(s []int32) Int32x8 {
	s = s[:8]
	return Int32x8{archsimd.LoadInt32x4(s), archsimd.LoadInt32x4(s[4:])}
}

// LoadInt32x8Array reads a vector from an array.
func LoadInt32x8Array(y *[8]int32) Int32x8 {
	return Int32x8{archsimd.LoadInt32x4(y[:]), archsimd.LoadInt32x4(y[4:])}
}

// LoadInt64x2 reads a vector from the start of a slice.
func LoadInt64x2(s []int64) Int64x2 {
	return Int64x2{archsimd.LoadInt64x2(s)}
}

// LoadInt64x2Array reads a vector from an array.
func LoadInt64x2Array(y *[2]int64) Int64x2 {
	return Int64x2{archsimd.LoadInt64x2Array(y)}
}

// LoadInt64x4 reads a vector from the start of a slice.
func LoadInt64x4(s []int64) Int64x4 {
	s = s[:4]
	return Int64x4{archsimd.LoadInt64x2(s), archsimd.LoadInt64x2(s[2:])}
}

// LoadInt64x4Array reads a vector from an array.
func LoadInt64x4Array(y *[4]int64) Int64x4 {
	return Int64x4{archsimd.LoadInt64x2(y[:]), archsimd.LoadInt64x2(y[2:])}
}

// LoadInt8x16 reads a vector from the start of a slice.
func LoadInt8x16(s []int8) Int8x16 {
	return Int8x16{archsimd.LoadInt8x16(s)}
}

// LoadInt8x16Array reads a vector from an array.
func LoadInt8x16Array(y *[16]int8) Int8x16 {
	return Int8x16{archsimd.LoadInt8x16Array(y)}
}

// LoadInt8x32 reads a vector from the start of a slice.
func LoadInt8x32(s []int8) Int8x32 {
	s = s[:32]
	return Int8x32{archsimd.LoadInt8x16(s), archsimd.LoadInt8x16(s[16:])}
}

// LoadInt8x32Array reads a vector from an array.
func LoadInt8x32Array(y *[32]int8) Int8x32 {
	return Int8x32{archsimd.LoadInt8x16(y[:]), archsimd.LoadInt8x16(y[16:])}
}

// LoadUint16x16 reads a vector from the start of a slice.
func LoadUint16x16(s []uint16) Uint16x16 {
	s = s[:16]
	return Uint16x16{archsimd.LoadUint16x8(s), archsimd.LoadUint16x8(s[8:])}
}

// LoadUint16x16Array reads a vector from an array.
func LoadUint16x16Array(y *[16]uint16) Uint16x16 {
	return Uint16x16{archsimd.LoadUint16x8(y[:]), archsimd.LoadUint16x8(y[8:])}
}

// LoadUint16x8 reads a vector from the start of a slice.
func LoadUint16x8(s []uint16) Uint16x8 {
	return Uint16x8{archsimd.LoadUint16x8(s)}
}

// LoadUint16x8Array reads a vector from an array.
func LoadUint16x8Array(y *[8]uint16) Uint16x8 {
	return Uint16x8{archsimd.LoadUint16x8Array(y)}
}

// LoadUint32x4 reads a vector from the start of a slice.
func LoadUint32x4(s []uint32) Uint32x4 {
	return Uint32x4{archsimd.LoadUint32x4(s)}
}

// LoadUint32x4Array reads a vector from an array.
func LoadUint32x4Array(y *[4]uint32) Uint32x4 {
	return Uint32x4{archsimd.LoadUint32x4Array(y)}
}

// LoadUint32x8 reads a vector from the start of a slice.
func LoadUint32x8(s []uint32) Uint32x8 {
	s = s[:8]
	return Uint32x8{archsimd.LoadUint32x4(s), archsimd.LoadUint32x4(s[4:])}
}

// LoadUint32x8Array reads a vector from an array.
func LoadUint32x8Array(y *[8]uint32) Uint32x8 {
	return Uint32x8{archsimd.LoadUint32x4(y[:]), archsimd.LoadUint32x4(y[4:])}
}

// LoadUint64x2 reads a vector from the start of a slice.
func LoadUint64x2(s []uint64) Uint64x2 {
	return Uint64x2{archsimd.LoadUint64x2(s)}
}

// LoadUint64x2Array reads a vector from an array.
func LoadUint64x2Array(y *[2]uint64) Uint64x2 {
	return Uint64x2{archsimd.LoadUint64x2Array(y)}
}

// LoadUint64x4 reads a vector from the start of a slice.
func LoadUint64x4(s []uint64) Uint64x4 {
	s = s[:4]
	return Uint64x4{archsimd.LoadUint64x2(s), archsimd.LoadUint64x2(s[2:])}
}

// LoadUint64x4Array reads a vector from an array.
func LoadUint64x4Array(y *[4]uint64) Uint64x4 {
	return Uint64x4{archsimd.LoadUint64x2(y[:]), archsimd.LoadUint64x2(y[2:])}
}

// LoadUint8x16 reads a vector from the start of a slice.
func LoadUint8x16(s []uint8) Uint8x16 {
	return Uint8x16{archsimd.LoadUint8x16(s)}
}

// LoadUint8x16Array reads a vector from an array.
func LoadUint8x16Array(y *[16]uint8) Uint8x16 {
	return Uint8x16{archsimd.LoadUint8x16Array(y)}
}

// LoadUint8x32 reads a vector from the start of a slice.
func LoadUint8x32(s []uint8) Uint8x32 {
	s = s[:32]
	return Uint8x32{archsimd.LoadUint8x16(s), archsimd.LoadUint8x16(s[16:])}
}

// LoadUint8x32Array reads a vector from an array.
func LoadUint8x32Array(y *[32]uint8) Uint8x32 {
	return Uint8x32{archsimd.LoadUint8x16(y[:]), archsimd.LoadUint8x16(y[16:])}
}

// Add is the method of the vectors for amd64.
func (x Float32x4) Add(y Float32x4) Float32x4 {
	return Float32x4{x.v.Add(y.v)}
}

// AddOddSubEven adds the odd elements and subtracts the even elements.
func (x Float32x4) AddOddSubEven(y Float32x4) Float32x4 {
	return Float32x4{x.v.Add(y.v.ToBits().Xor(archsimd.LoadUint32x4Array(&evenSigns)).BitsToFloat32())}
}

// AsUint32x4 is the method of the vectors for amd64.
func (x Float32x4) AsUint32x4() Uint32x4 {
	return Uint32x4{x.v.ToBits()}
}

// ConcatPermuteScalars returns the elements a and b of x, and c and d of y. The indices from 4 (from 2 for 64 bits) select the elements of y.
func (x Float32x4) ConcatPermuteScalars(a, b, c, d uint8, y Float32x4) Float32x4 {
	return Float32x4{shuffle(x.v.ToBits(), y.v.ToBits(), uint16(a)<<12|uint16(b)<<8|uint16(c)<<4|uint16(d)).BitsToFloat32()}
}

// ConvertToFloat64 is the method of the vectors for amd64.
func (x Float32x4) ConvertToFloat64() Float64x4 {
	return Float64x4{convertLo2ToFloat64Float32x4(x.v), convertLo2ToFloat64Float32x4(hiToLoFloat32x4(x.v))}
}

// ConvertToInt32 is the method of the vectors for amd64.
func (x Float32x4) ConvertToInt32() Int32x4 {
	return Int32x4{x.v.ConvertToInt32()}
}

// Div is the method of the vectors for amd64.
func (x Float32x4) Div(y Float32x4) Float32x4 {
	return Float32x4{x.v.Div(y.v)}
}

// GetElem is the method of the vectors for amd64.
func (x Float32x4) GetElem(index uint8) float32 {
	return x.v.GetElem(index)
}

// Greater is the method of the vectors for amd64.
func (x Float32x4) Greater(y Float32x4) Mask32x4 {
	return Mask32x4{x.v.Greater(y.v)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Float32x4) Max(y Float32x4) Float32x4 {
	return Float32x4{x.v.IfElse(x.v.Greater(y.v), y.v)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Float32x4) Min(y Float32x4) Float32x4 {
	return Float32x4{x.v.IfElse(x.v.Less(y.v), y.v)}
}

// Mul is the method of the vectors for amd64.
func (x Float32x4) Mul(y Float32x4) Float32x4 {
	return Float32x4{x.v.Mul(y.v)}
}

// MulAdd is the method of the vectors for amd64.
func (x Float32x4) MulAdd(y, z Float32x4) Float32x4 {
	return Float32x4{x.v.MulAdd(y.v, z.v)}
}

// Round is the method of the vectors for amd64.
func (x Float32x4) Round() Float32x4 {
	return Float32x4{x.v.Round()}
}

// Store is the method of the vectors for amd64.
func (x Float32x4) Store(s []float32) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Float32x4) StoreArray(y *[4]float32) {
	x.v.StoreArray(y)
}

// Sub is the method of the vectors for amd64.
func (x Float32x4) Sub(y Float32x4) Float32x4 {
	return Float32x4{x.v.Sub(y.v)}
}

// ToBits is the method of the vectors for amd64.
func (x Float32x4) ToBits() Uint32x4 {
	return Uint32x4{x.v.ToBits()}
}

// Add is the method of the vectors for amd64.
func (x Float64x2) Add(y Float64x2) Float64x2 {
	return Float64x2{x.v.Add(y.v)}
}

// ConcatPermuteScalars returns the elements a and b of x, and c and d of y. The indices from 4 (from 2 for 64 bits) select the elements of y.
func (x Float64x2) ConcatPermuteScalars(a, b uint8, y Float64x2) Float64x2 {
	values := [4]float64{x.v.GetElem(0), x.v.GetElem(1), y.v.GetElem(0), y.v.GetElem(1)}
	return Float64x2{x.v.SetElem(0, values[a]).SetElem(1, values[b])}
}

// ConvertToFloat32 is the method of the vectors for amd64.
func (x Float64x2) ConvertToFloat32() Float32x4 {
	return Float32x4{convertToFloat32Float64x2(x.v)}
}

// MulAdd is the method of the vectors for amd64.
func (x Float64x2) MulAdd(y, z Float64x2) Float64x2 {
	return Float64x2{x.v.MulAdd(y.v, z.v)}
}

// Store is the method of the vectors for amd64.
func (x Float64x2) Store(s []float64) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Float64x2) StoreArray(y *[2]float64) {
	x.v.StoreArray(y)
}

// Sub is the method of the vectors for amd64.
func (x Float64x2) Sub(y Float64x2) Float64x2 {
	return Float64x2{x.v.Sub(y.v)}
}

// ToBits is the method of the vectors for amd64.
func (x Float64x2) ToBits() Uint64x2 {
	return Uint64x2{x.v.ToBits()}
}

// AddSaturated is the method of the vectors for amd64.
func (x Int8x16) AddSaturated(y Int8x16) Int8x16 {
	return Int8x16{x.v.AddSaturated(y.v)}
}

// ExtendToInt16 is the method of the vectors for amd64.
func (x Int8x16) ExtendToInt16() Int16x16 {
	return Int16x16{x.v.ExtendLo8ToInt16(), x.v.ExtendHi8ToInt16()}
}

// Store is the method of the vectors for amd64.
func (x Int8x16) Store(s []int8) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Int8x16) StoreArray(y *[16]int8) {
	x.v.StoreArray(y)
}

// SubSaturated is the method of the vectors for amd64.
func (x Int8x16) SubSaturated(y Int8x16) Int8x16 {
	return Int8x16{x.v.SubSaturated(y.v)}
}

// ToBits is the method of the vectors for amd64.
func (x Int8x16) ToBits() Uint8x16 {
	return Uint8x16{x.v.ToBits()}
}

// Abs is the method of the vectors for amd64.
func (x Int16x8) Abs() Int16x8 {
	return Int16x8{x.v.Abs()}
}

// Add is the method of the vectors for amd64.
func (x Int16x8) Add(y Int16x8) Int16x8 {
	return Int16x8{x.v.Add(y.v)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Int16x8) AddSaturated(y Int16x8) Int16x8 {
	return Int16x8{x.v.AddSaturated(y.v)}
}

// AsInt64x2 is the method of the vectors for amd64.
func (x Int16x8) AsInt64x2() Int64x2 {
	return Int64x2{x.v.ToBits().ReshapeToUint64s().BitsToInt64()}
}

// AsUint16x8 is the method of the vectors for amd64.
func (x Int16x8) AsUint16x8() Uint16x8 {
	return Uint16x8{x.v.ToBits()}
}

// AsUint64x2 is the method of the vectors for amd64.
func (x Int16x8) AsUint64x2() Uint64x2 {
	return Uint64x2{x.v.ToBits().ReshapeToUint64s()}
}

// AsUint8x16 is the method of the vectors for amd64.
func (x Int16x8) AsUint8x16() Uint8x16 {
	return Uint8x16{x.v.ToBits().ReshapeToUint8s()}
}

// DotProductPairs multiplies the elements and adds the products of adjacent elements.
func (x Int16x8) DotProductPairs(y Int16x8) Int32x4 {
	a, b := x.v.ToBits().ReshapeToUint32s().BitsToInt32(), y.v.ToBits().ReshapeToUint32s().BitsToInt32()
	even := a.ShiftAllLeft(16).ShiftAllRight(16).Mul(b.ShiftAllLeft(16).ShiftAllRight(16))
	return Int32x4{even.Add(a.ShiftAllRight(16).Mul(b.ShiftAllRight(16)))}
}

// ExtendToInt32 is the method of the vectors for amd64.
func (x Int16x8) ExtendToInt32() Int32x8 {
	return Int32x8{x.v.ExtendLo4ToInt32(), x.v.ExtendHi4ToInt32()}
}

// Greater is the method of the vectors for amd64.
func (x Int16x8) Greater(y Int16x8) Mask16x8 {
	return Mask16x8{x.v.Greater(y.v)}
}

// GreaterEqual is the method of the vectors for amd64.
func (x Int16x8) GreaterEqual(y Int16x8) Mask16x8 {
	return Mask16x8{x.v.GreaterEqual(y.v)}
}

// InterleaveHi is the method of the vectors for amd64.
func (x Int16x8) InterleaveHi(y Int16x8) Int16x8 {
	return Int16x8{interleaveHiInt16x8(x.v, y.v)}
}

// InterleaveLo is the method of the vectors for amd64.
func (x Int16x8) InterleaveLo(y Int16x8) Int16x8 {
	return Int16x8{interleaveLoInt16x8(x.v, y.v)}
}

// Less is the method of the vectors for amd64.
func (x Int16x8) Less(y Int16x8) Mask16x8 {
	return Mask16x8{x.v.Less(y.v)}
}

// Masked is the method of the vectors for amd64.
func (x Int16x8) Masked(mask Mask16x8) Int16x8 {
	return Int16x8{x.v.Masked(mask.v)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Int16x8) Max(y Int16x8) Int16x8 {
	return Int16x8{x.v.Max(y.v)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Int16x8) Min(y Int16x8) Int16x8 {
	return Int16x8{x.v.Min(y.v)}
}

// Mul is the method of the vectors for amd64.
func (x Int16x8) Mul(y Int16x8) Int16x8 {
	return Int16x8{x.v.Mul(y.v)}
}

// MulHigh returns the upper 16 bits of the products.
func (x Int16x8) MulHigh(y Int16x8) Int16x8 {
	low, high := x.v.MulWidenLo(y.v), x.v.MulWidenHi(y.v)
	return Int16x8{concatOddUint16x8(low.ToBits().ReshapeToUint16s(), high.ToBits().ReshapeToUint16s()).BitsToInt16()}
}

// MulSign multiplies x by the sign of y, which is -1, 0 or 1.
func (x Int16x8) MulSign(y Int16x8) Int16x8 {
	sign := y.v.ShiftAllRight(15)
	return Int16x8{x.v.Xor(sign).Sub(sign).AndNot(y.v.Equal(archsimd.Int16x8{}).ToInt16x8())}
}

// Neg is the method of the vectors for amd64.
func (x Int16x8) Neg() Int16x8 {
	return Int16x8{x.v.Neg()}
}

// Or is the method of the vectors for amd64.
func (x Int16x8) Or(y Int16x8) Int16x8 {
	return Int16x8{x.v.Or(y.v)}
}

// ShiftAllLeft is the method of the vectors for amd64.
func (x Int16x8) ShiftAllLeft(shift uint64) Int16x8 {
	return Int16x8{x.v.ShiftAllLeft(shift)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Int16x8) ShiftAllRight(shift uint64) Int16x8 {
	return Int16x8{x.v.ShiftAllRight(shift)}
}

// Store is the method of the vectors for amd64.
func (x Int16x8) Store(s []int16) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Int16x8) StoreArray(y *[8]int16) {
	x.v.StoreArray(y)
}

// Sub is the method of the vectors for amd64.
func (x Int16x8) Sub(y Int16x8) Int16x8 {
	return Int16x8{x.v.Sub(y.v)}
}

// SubSaturated is the method of the vectors for amd64.
func (x Int16x8) SubSaturated(y Int16x8) Int16x8 {
	return Int16x8{x.v.SubSaturated(y.v)}
}

// ToBits is the method of the vectors for amd64.
func (x Int16x8) ToBits() Uint16x8 {
	return Uint16x8{x.v.ToBits()}
}

// Add is the method of the vectors for amd64.
func (x Int32x4) Add(y Int32x4) Int32x4 {
	return Int32x4{x.v.Add(y.v)}
}

// AsInt16x8 is the method of the vectors for amd64.
func (x Int32x4) AsInt16x8() Int16x8 {
	return Int16x8{x.v.ToBits().ReshapeToUint16s().BitsToInt16()}
}

// AsUint64x2 is the method of the vectors for amd64.
func (x Int32x4) AsUint64x2() Uint64x2 {
	return Uint64x2{x.v.ToBits().ReshapeToUint64s()}
}

// AsUint8x16 is the method of the vectors for amd64.
func (x Int32x4) AsUint8x16() Uint8x16 {
	return Uint8x16{x.v.ToBits().ReshapeToUint8s()}
}

// ConcatAddPairs is the method of the vectors for amd64.
func (x Int32x4) ConcatAddPairs(y Int32x4) Int32x4 {
	return Int32x4{concatAddPairsInt32x4(x.v, y.v)}
}

// ConcatPermuteScalars returns the elements a and b of x, and c and d of y. The indices from 4 (from 2 for 64 bits) select the elements of y.
func (x Int32x4) ConcatPermuteScalars(a, b, c, d uint8, y Int32x4) Int32x4 {
	return Int32x4{shuffle(x.v.ToBits(), y.v.ToBits(), uint16(a)<<12|uint16(b)<<8|uint16(c)<<4|uint16(d)).BitsToInt32()}
}

// ConvertToFloat32 is the method of the vectors for amd64.
func (x Int32x4) ConvertToFloat32() Float32x4 {
	return Float32x4{x.v.ConvertToFloat32()}
}

// ConvertToFloat64 is the method of the vectors for amd64.
func (x Int32x4) ConvertToFloat64() Float64x4 {
	return Float64x4{x.v.ConvertLo2ToFloat64(), hiToLoInt32x4(x.v).ConvertLo2ToFloat64()}
}

// ExtendToInt64 is the method of the vectors for amd64.
func (x Int32x4) ExtendToInt64() Int64x4 {
	return Int64x4{x.v.ExtendLo2ToInt64(), x.v.ExtendHi2ToInt64()}
}

// GetElem is the method of the vectors for amd64.
func (x Int32x4) GetElem(index uint8) int32 {
	return x.v.GetElem(index)
}

// InterleaveHi is the method of the vectors for amd64.
func (x Int32x4) InterleaveHi(y Int32x4) Int32x4 {
	return Int32x4{interleaveHiInt32x4(x.v, y.v)}
}

// InterleaveLo is the method of the vectors for amd64.
func (x Int32x4) InterleaveLo(y Int32x4) Int32x4 {
	return Int32x4{interleaveLoInt32x4(x.v, y.v)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Int32x4) Max(y Int32x4) Int32x4 {
	return Int32x4{x.v.Max(y.v)}
}

// Mul is the method of the vectors for amd64.
func (x Int32x4) Mul(y Int32x4) Int32x4 {
	return Int32x4{x.v.Mul(y.v)}
}

// MulSign multiplies x by the sign of y, which is -1, 0 or 1.
func (x Int32x4) MulSign(y Int32x4) Int32x4 {
	sign := y.v.ShiftAllRight(31)
	return Int32x4{x.v.Xor(sign).Sub(sign).AndNot(y.v.Equal(archsimd.Int32x4{}).ToInt32x4())}
}

// MulWidenEven multiplies the elements with an even index. The products have two times the bits.
func (x Int32x4) MulWidenEven(y Int32x4) Int64x2 {
	return Int64x2{evenDoubleWords(x.v.ToBits()).BitsToInt32().MulWidenLo(evenDoubleWords(y.v.ToBits()).BitsToInt32())}
}

// Or is the method of the vectors for amd64.
func (x Int32x4) Or(y Int32x4) Int32x4 {
	return Int32x4{x.v.Or(y.v)}
}

// PermuteScalars returns the elements at the indices.
func (x Int32x4) PermuteScalars(a, b, c, d uint8) Int32x4 {
	return x.ConcatPermuteScalars(a, b, c, d, x)
}

// SaturateToInt16Concat is the method of the vectors for amd64.
func (x Int32x4) SaturateToInt16Concat(y Int32x4) Int16x8 {
	low, high := archsimd.BroadcastInt32x4(-1<<15), archsimd.BroadcastInt32x4(1<<15-1)
	return Int16x8{concatEvenInt16x8(x.v.Max(low).Min(high).ToBits().ReshapeToUint16s().BitsToInt16(),
		y.v.Max(low).Min(high).ToBits().ReshapeToUint16s().BitsToInt16())}
}

// SaturateToUint16Concat is the method of the vectors for amd64.
func (x Int32x4) SaturateToUint16Concat(y Int32x4) Uint16x8 {
	low, high := archsimd.Int32x4{}, archsimd.BroadcastInt32x4(1<<16-1)
	return Uint16x8{concatEvenUint16x8(x.v.Max(low).Min(high).ToBits().ReshapeToUint16s(), y.v.Max(low).Min(high).ToBits().ReshapeToUint16s())}
}

// ShiftRight shifts each element to the right by the number of bits in the same element of shift. The largest number is 127.
func (x Int32x4) ShiftRight(shift Uint32x4) Int32x4 {
	return Int32x4{shiftRightInt32x4(x.v, shift.v)}
}

// Store is the method of the vectors for amd64.
func (x Int32x4) Store(s []int32) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Int32x4) StoreArray(y *[4]int32) {
	x.v.StoreArray(y)
}

// Sub is the method of the vectors for amd64.
func (x Int32x4) Sub(y Int32x4) Int32x4 {
	return Int32x4{x.v.Sub(y.v)}
}

// ToBits is the method of the vectors for amd64.
func (x Int32x4) ToBits() Uint32x4 {
	return Uint32x4{x.v.ToBits()}
}

// Xor is the method of the vectors for amd64.
func (x Int32x4) Xor(y Int32x4) Int32x4 {
	return Int32x4{x.v.Xor(y.v)}
}

// Add is the method of the vectors for amd64.
func (x Int64x2) Add(y Int64x2) Int64x2 {
	return Int64x2{x.v.Add(y.v)}
}

// AsInt16x8 is the method of the vectors for amd64.
func (x Int64x2) AsInt16x8() Int16x8 {
	return Int16x8{x.v.ToBits().ReshapeToUint16s().BitsToInt16()}
}

// GetElem is the method of the vectors for amd64.
func (x Int64x2) GetElem(index uint8) int64 {
	return x.v.GetElem(index)
}

// SetElem is the method of the vectors for amd64.
func (x Int64x2) SetElem(index uint8, y int64) Int64x2 {
	return Int64x2{x.v.SetElem(index, y)}
}

// Store is the method of the vectors for amd64.
func (x Int64x2) Store(s []int64) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Int64x2) StoreArray(y *[2]int64) {
	x.v.StoreArray(y)
}

// ToBits is the method of the vectors for amd64.
func (x Int64x2) ToBits() Uint64x2 {
	return Uint64x2{x.v.ToBits()}
}

// ToInt8x16 is the method of the vectors for amd64.
func (x Mask8x16) ToInt8x16() Int8x16 {
	return Int8x16{x.v.ToInt8x16()}
}

// And is the method of the vectors for amd64.
func (x Mask16x8) And(y Mask16x8) Mask16x8 {
	return Mask16x8{x.v.And(y.v)}
}

// ToBits is the method of the vectors for amd64.
func (x Mask32x4) ToBits() uint8 {
	bits := x.v.ToInt32x4().ToBits().And(archsimd.LoadUint32x4Array(&laneBits)).ReshapeToUint64s()
	all := bits.GetElem(0) | bits.GetElem(1)
	return uint8(all | all>>32)
}

// ToInt32x4 is the method of the vectors for amd64.
func (x Mask32x4) ToInt32x4() Int32x4 {
	return Int32x4{x.v.ToInt32x4()}
}

// Add is the method of the vectors for amd64.
func (x Uint8x16) Add(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Add(y.v)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Uint8x16) AddSaturated(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.AddSaturated(y.v)}
}

// And is the method of the vectors for amd64.
func (x Uint8x16) And(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.And(y.v)}
}

// AndNot is the method of the vectors for amd64.
func (x Uint8x16) AndNot(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.AndNot(y.v)}
}

// AsInt16x8 is the method of the vectors for amd64.
func (x Uint8x16) AsInt16x8() Int16x8 {
	return Int16x8{x.v.ReshapeToUint16s().BitsToInt16()}
}

// AsUint16x8 is the method of the vectors for amd64.
func (x Uint8x16) AsUint16x8() Uint16x8 {
	return Uint16x8{x.v.ReshapeToUint16s()}
}

// AsUint32x4 is the method of the vectors for amd64.
func (x Uint8x16) AsUint32x4() Uint32x4 {
	return Uint32x4{x.v.ReshapeToUint32s()}
}

// AsUint64x2 is the method of the vectors for amd64.
func (x Uint8x16) AsUint64x2() Uint64x2 {
	return Uint64x2{x.v.ReshapeToUint64s()}
}

// Average is the method of the vectors for amd64.
func (x Uint8x16) Average(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Average(y.v)}
}

// BitsToInt8 is the method of the vectors for amd64.
func (x Uint8x16) BitsToInt8() Int8x16 {
	return Int8x16{x.v.BitsToInt8()}
}

// DotProductPairsSaturated multiplies the elements, adds the products of adjacent elements and limits the sums.
func (x Uint8x16) DotProductPairsSaturated(y Int8x16) Int16x8 {
	a, b := x.v.ReshapeToUint16s(), y.v.ToBits().ReshapeToUint16s().BitsToInt16()
	even := a.ShiftAllLeft(8).ShiftAllRight(8).BitsToInt16().Mul(b.ShiftAllLeft(8).ShiftAllRight(8))
	return Int16x8{even.AddSaturated(a.ShiftAllRight(8).BitsToInt16().Mul(b.ShiftAllRight(8)))}
}

// Equal is the method of the vectors for amd64.
func (x Uint8x16) Equal(y Uint8x16) Mask8x16 {
	return Mask8x16{x.v.Equal(y.v)}
}

// ExtendLo8ToUint16 is the method of the vectors for amd64.
func (x Uint8x16) ExtendLo8ToUint16() Uint16x8 {
	return Uint16x8{x.v.ExtendLo8ToUint16()}
}

// ExtendLo8ToUint32 is the method of the vectors for amd64.
func (x Uint8x16) ExtendLo8ToUint32() Uint32x8 {
	return Uint16x8{x.v.ExtendLo8ToUint16()}.ExtendToUint32()
}

// ExtendToUint16 is the method of the vectors for amd64.
func (x Uint8x16) ExtendToUint16() Uint16x16 {
	return Uint16x16{x.v.ExtendLo8ToUint16(), x.v.ExtendHi8ToUint16()}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint8x16) Max(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Max(y.v)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint8x16) Min(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Min(y.v)}
}

// Or is the method of the vectors for amd64.
func (x Uint8x16) Or(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Or(y.v)}
}

// PermuteOrZero returns the bytes at the indices. A negative index gives zero, and the bits 4 to 6 have no effect.
func (x Uint8x16) PermuteOrZero(indices Int8x16) Uint8x16 {
	return Uint8x16{lookupOrZeroUint8x16(x.v, indices.v.ToBits().And(archsimd.BroadcastUint8x16(0x8F)))}
}

// ReshapeToUint16s is the method of the vectors for amd64.
func (x Uint8x16) ReshapeToUint16s() Uint16x8 {
	return Uint16x8{x.v.ReshapeToUint16s()}
}

// ReshapeToUint32s is the method of the vectors for amd64.
func (x Uint8x16) ReshapeToUint32s() Uint32x4 {
	return Uint32x4{x.v.ReshapeToUint32s()}
}

// ReshapeToUint64s is the method of the vectors for amd64.
func (x Uint8x16) ReshapeToUint64s() Uint64x2 {
	return Uint64x2{x.v.ReshapeToUint64s()}
}

// SetElem is the method of the vectors for amd64.
func (x Uint8x16) SetElem(index uint8, y uint8) Uint8x16 {
	return Uint8x16{x.v.SetElem(index, y)}
}

// Store is the method of the vectors for amd64.
func (x Uint8x16) Store(s []uint8) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Uint8x16) StoreArray(y *[16]uint8) {
	x.v.StoreArray(y)
}

// Sub is the method of the vectors for amd64.
func (x Uint8x16) Sub(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Sub(y.v)}
}

// SubSaturated is the method of the vectors for amd64.
func (x Uint8x16) SubSaturated(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.SubSaturated(y.v)}
}

// SumOf8AbsDiff adds the absolute differences of each group of 8 bytes.
func (x Uint8x16) SumOf8AbsDiff(y Uint8x16) Uint64x2 {
	// The sums start in the bytes. Each step adds adjacent elements into elements with two times the size.
	bytes := x.v.SubSaturated(y.v).Or(y.v.SubSaturated(x.v)).ReshapeToUint16s()
	words := bytes.ShiftAllLeft(8).ShiftAllRight(8).Add(bytes.ShiftAllRight(8)).ReshapeToUint64s()
	words = words.Add(words.ShiftAllRight(32))
	return Uint64x2{words.Add(words.ShiftAllRight(16)).ShiftAllLeft(48).ShiftAllRight(48)}
}

// Xor is the method of the vectors for amd64.
func (x Uint8x16) Xor(y Uint8x16) Uint8x16 {
	return Uint8x16{x.v.Xor(y.v)}
}

// Add is the method of the vectors for amd64.
func (x Uint16x8) Add(y Uint16x8) Uint16x8 {
	return Uint16x8{x.v.Add(y.v)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Uint16x8) AddSaturated(y Uint16x8) Uint16x8 {
	return Uint16x8{x.v.AddSaturated(y.v)}
}

// AsInt8x16 is the method of the vectors for amd64.
func (x Uint16x8) AsInt8x16() Int8x16 {
	return Int8x16{x.v.ReshapeToUint8s().BitsToInt8()}
}

// AsUint32x4 is the method of the vectors for amd64.
func (x Uint16x8) AsUint32x4() Uint32x4 {
	return Uint32x4{x.v.ReshapeToUint32s()}
}

// AsUint64x2 is the method of the vectors for amd64.
func (x Uint16x8) AsUint64x2() Uint64x2 {
	return Uint64x2{x.v.ReshapeToUint64s()}
}

// AsUint8x16 is the method of the vectors for amd64.
func (x Uint16x8) AsUint8x16() Uint8x16 {
	return Uint8x16{x.v.ReshapeToUint8s()}
}

// BitsToInt16 is the method of the vectors for amd64.
func (x Uint16x8) BitsToInt16() Int16x8 {
	return Int16x8{x.v.BitsToInt16()}
}

// ExtendToUint32 is the method of the vectors for amd64.
func (x Uint16x8) ExtendToUint32() Uint32x8 {
	return Uint32x8{x.v.ExtendLo4ToUint32(), x.v.ExtendHi4ToUint32()}
}

// GetElem is the method of the vectors for amd64.
func (x Uint16x8) GetElem(index uint8) uint16 {
	return x.v.GetElem(index)
}

// InterleaveHi is the method of the vectors for amd64.
func (x Uint16x8) InterleaveHi(y Uint16x8) Uint16x8 {
	return Uint16x8{interleaveHiUint16x8(x.v, y.v)}
}

// InterleaveLo is the method of the vectors for amd64.
func (x Uint16x8) InterleaveLo(y Uint16x8) Uint16x8 {
	return Uint16x8{interleaveLoUint16x8(x.v, y.v)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint16x8) Max(y Uint16x8) Uint16x8 {
	return Uint16x8{x.v.Max(y.v)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint16x8) Min(y Uint16x8) Uint16x8 {
	return Uint16x8{x.v.Min(y.v)}
}

// Mul is the method of the vectors for amd64.
func (x Uint16x8) Mul(y Uint16x8) Uint16x8 {
	return Uint16x8{x.v.Mul(y.v)}
}

// MulHigh returns the upper 16 bits of the products.
func (x Uint16x8) MulHigh(y Uint16x8) Uint16x8 {
	low, high := x.v.MulWidenLo(y.v), x.v.MulWidenHi(y.v)
	return Uint16x8{concatOddUint16x8(low.ReshapeToUint16s(), high.ReshapeToUint16s())}
}

// ReshapeToUint32s is the method of the vectors for amd64.
func (x Uint16x8) ReshapeToUint32s() Uint32x4 {
	return Uint32x4{x.v.ReshapeToUint32s()}
}

// ReshapeToUint64s is the method of the vectors for amd64.
func (x Uint16x8) ReshapeToUint64s() Uint64x2 {
	return Uint64x2{x.v.ReshapeToUint64s()}
}

// ReshapeToUint8s is the method of the vectors for amd64.
func (x Uint16x8) ReshapeToUint8s() Uint8x16 {
	return Uint8x16{x.v.ReshapeToUint8s()}
}

// SetElem is the method of the vectors for amd64.
func (x Uint16x8) SetElem(index uint8, y uint16) Uint16x8 {
	return Uint16x8{x.v.SetElem(index, y)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Uint16x8) ShiftAllRight(shift uint64) Uint16x8 {
	return Uint16x8{x.v.ShiftAllRight(shift)}
}

// Store is the method of the vectors for amd64.
func (x Uint16x8) Store(s []uint16) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Uint16x8) StoreArray(y *[8]uint16) {
	x.v.StoreArray(y)
}

// SubSaturated is the method of the vectors for amd64.
func (x Uint16x8) SubSaturated(y Uint16x8) Uint16x8 {
	return Uint16x8{x.v.SubSaturated(y.v)}
}

// And is the method of the vectors for amd64.
func (x Uint32x4) And(y Uint32x4) Uint32x4 {
	return Uint32x4{x.v.And(y.v)}
}

// AndNot is the method of the vectors for amd64.
func (x Uint32x4) AndNot(y Uint32x4) Uint32x4 {
	return Uint32x4{x.v.AndNot(y.v)}
}

// AsUint16x8 is the method of the vectors for amd64.
func (x Uint32x4) AsUint16x8() Uint16x8 {
	return Uint16x8{x.v.ReshapeToUint16s()}
}

// AsUint64x2 is the method of the vectors for amd64.
func (x Uint32x4) AsUint64x2() Uint64x2 {
	return Uint64x2{x.v.ReshapeToUint64s()}
}

// AsUint8x16 is the method of the vectors for amd64.
func (x Uint32x4) AsUint8x16() Uint8x16 {
	return Uint8x16{x.v.ReshapeToUint8s()}
}

// BitsToInt32 is the method of the vectors for amd64.
func (x Uint32x4) BitsToInt32() Int32x4 {
	return Int32x4{x.v.BitsToInt32()}
}

// ConcatPermuteScalars returns the elements a and b of x, and c and d of y. The indices from 4 (from 2 for 64 bits) select the elements of y.
func (x Uint32x4) ConcatPermuteScalars(a, b, c, d uint8, y Uint32x4) Uint32x4 {
	return Uint32x4{shuffle(x.v, y.v, uint16(a)<<12|uint16(b)<<8|uint16(c)<<4|uint16(d))}
}

// Equal is the method of the vectors for amd64.
func (x Uint32x4) Equal(y Uint32x4) Mask32x4 {
	return Mask32x4{x.v.Equal(y.v)}
}

// GetElem is the method of the vectors for amd64.
func (x Uint32x4) GetElem(index uint8) uint32 {
	return x.v.GetElem(index)
}

// InterleaveHi is the method of the vectors for amd64.
func (x Uint32x4) InterleaveHi(y Uint32x4) Uint32x4 {
	return Uint32x4{interleaveHiUint32x4(x.v, y.v)}
}

// InterleaveLo is the method of the vectors for amd64.
func (x Uint32x4) InterleaveLo(y Uint32x4) Uint32x4 {
	return Uint32x4{interleaveLoUint32x4(x.v, y.v)}
}

// MulWidenEven multiplies the elements with an even index. The products have two times the bits.
func (x Uint32x4) MulWidenEven(y Uint32x4) Uint64x2 {
	return Uint64x2{evenDoubleWords(x.v).MulWidenLo(evenDoubleWords(y.v))}
}

// Or is the method of the vectors for amd64.
func (x Uint32x4) Or(y Uint32x4) Uint32x4 {
	return Uint32x4{x.v.Or(y.v)}
}

// PermuteScalars returns the elements at the indices.
func (x Uint32x4) PermuteScalars(a, b, c, d uint8) Uint32x4 {
	return x.ConcatPermuteScalars(a, b, c, d, x)
}

// ReshapeToUint16s is the method of the vectors for amd64.
func (x Uint32x4) ReshapeToUint16s() Uint16x8 {
	return Uint16x8{x.v.ReshapeToUint16s()}
}

// ReshapeToUint64s is the method of the vectors for amd64.
func (x Uint32x4) ReshapeToUint64s() Uint64x2 {
	return Uint64x2{x.v.ReshapeToUint64s()}
}

// ReshapeToUint8s is the method of the vectors for amd64.
func (x Uint32x4) ReshapeToUint8s() Uint8x16 {
	return Uint8x16{x.v.ReshapeToUint8s()}
}

// SetElem is the method of the vectors for amd64.
func (x Uint32x4) SetElem(index uint8, y uint32) Uint32x4 {
	return Uint32x4{x.v.SetElem(index, y)}
}

// Store is the method of the vectors for amd64.
func (x Uint32x4) Store(s []uint32) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Uint32x4) StoreArray(y *[4]uint32) {
	x.v.StoreArray(y)
}

// Xor is the method of the vectors for amd64.
func (x Uint32x4) Xor(y Uint32x4) Uint32x4 {
	return Uint32x4{x.v.Xor(y.v)}
}

// Add is the method of the vectors for amd64.
func (x Uint64x2) Add(y Uint64x2) Uint64x2 {
	return Uint64x2{x.v.Add(y.v)}
}

// AsInt32x4 is the method of the vectors for amd64.
func (x Uint64x2) AsInt32x4() Int32x4 {
	return Int32x4{x.v.ReshapeToUint32s().BitsToInt32()}
}

// AsUint16x8 is the method of the vectors for amd64.
func (x Uint64x2) AsUint16x8() Uint16x8 {
	return Uint16x8{x.v.ReshapeToUint16s()}
}

// AsUint32x4 is the method of the vectors for amd64.
func (x Uint64x2) AsUint32x4() Uint32x4 {
	return Uint32x4{x.v.ReshapeToUint32s()}
}

// AsUint8x16 is the method of the vectors for amd64.
func (x Uint64x2) AsUint8x16() Uint8x16 {
	return Uint8x16{x.v.ReshapeToUint8s()}
}

// BitsToInt64 is the method of the vectors for amd64.
func (x Uint64x2) BitsToInt64() Int64x2 {
	return Int64x2{x.v.BitsToInt64()}
}

// GetElem is the method of the vectors for amd64.
func (x Uint64x2) GetElem(index uint8) uint64 {
	return x.v.GetElem(index)
}

// InterleaveHi is the method of the vectors for amd64.
func (x Uint64x2) InterleaveHi(y Uint64x2) Uint64x2 {
	return Uint64x2{interleaveHiUint64x2(x.v, y.v)}
}

// InterleaveLo is the method of the vectors for amd64.
func (x Uint64x2) InterleaveLo(y Uint64x2) Uint64x2 {
	return Uint64x2{interleaveLoUint64x2(x.v, y.v)}
}

// ReshapeToUint16s is the method of the vectors for amd64.
func (x Uint64x2) ReshapeToUint16s() Uint16x8 {
	return Uint16x8{x.v.ReshapeToUint16s()}
}

// ReshapeToUint32s is the method of the vectors for amd64.
func (x Uint64x2) ReshapeToUint32s() Uint32x4 {
	return Uint32x4{x.v.ReshapeToUint32s()}
}

// ReshapeToUint8s is the method of the vectors for amd64.
func (x Uint64x2) ReshapeToUint8s() Uint8x16 {
	return Uint8x16{x.v.ReshapeToUint8s()}
}

// SetElem is the method of the vectors for amd64.
func (x Uint64x2) SetElem(index uint8, y uint64) Uint64x2 {
	return Uint64x2{x.v.SetElem(index, y)}
}

// Store is the method of the vectors for amd64.
func (x Uint64x2) Store(s []uint64) {
	x.v.Store(s)
}

// StoreArray is the method of the vectors for amd64.
func (x Uint64x2) StoreArray(y *[2]uint64) {
	x.v.StoreArray(y)
}

// Abs is the method of the vectors for amd64.
func (x Float32x8) Abs() Float32x8 {
	return Float32x8{x.lo.Abs(), x.hi.Abs()}
}

// Add is the method of the vectors for amd64.
func (x Float32x8) Add(y Float32x8) Float32x8 {
	return Float32x8{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// AddOddSubEven adds the odd elements and subtracts the even elements.
func (x Float32x8) AddOddSubEven(y Float32x8) Float32x8 {
	return Float32x8{Float32x4{x.lo}.AddOddSubEven(Float32x4{y.lo}).v, Float32x4{x.hi}.AddOddSubEven(Float32x4{y.hi}).v}
}

// AsInt32x8 is the method of the vectors for amd64.
func (x Float32x8) AsInt32x8() Int32x8 {
	return Int32x8{x.lo.ToBits().BitsToInt32(), x.hi.ToBits().BitsToInt32()}
}

// AsUint32x8 is the method of the vectors for amd64.
func (x Float32x8) AsUint32x8() Uint32x8 {
	return Uint32x8{x.lo.ToBits(), x.hi.ToBits()}
}

// ConcatAddPairsGrouped is the method of the vectors for amd64.
func (x Float32x8) ConcatAddPairsGrouped(y Float32x8) Float32x8 {
	return Float32x8{concatAddPairsFloat32x4(x.lo, y.lo), concatAddPairsFloat32x4(x.hi, y.hi)}
}

// ConcatPermute128Scalars returns two halves. The indices 0 and 1 select the halves of x, and 2 and 3 the halves of y.
func (x Float32x8) ConcatPermute128Scalars(lo, hi uint8, y Float32x8) Float32x8 {
	halves := func(i uint8) archsimd.Float32x4 {
		switch i {
		case 0:
			return x.lo
		case 1:
			return x.hi
		case 2:
			return y.lo
		}
		return y.hi
	}
	return Float32x8{halves(lo), halves(hi)}
}

// ConcatPermuteScalarsGrouped is the method ConcatPermuteScalars for each half.
func (x Float32x8) ConcatPermuteScalarsGrouped(a, b, c, d uint8, y Float32x8) Float32x8 {
	order := uint16(a)<<12 | uint16(b)<<8 | uint16(c)<<4 | uint16(d)
	return Float32x8{shuffle(x.lo.ToBits(), y.lo.ToBits(), order).BitsToFloat32(), shuffle(x.hi.ToBits(), y.hi.ToBits(), order).BitsToFloat32()}
}

// ConvertToInt32 is the method of the vectors for amd64.
func (x Float32x8) ConvertToInt32() Int32x8 {
	return Int32x8{Float32x4{x.lo}.ConvertToInt32().v, Float32x4{x.hi}.ConvertToInt32().v}
}

// Div is the method of the vectors for amd64.
func (x Float32x8) Div(y Float32x8) Float32x8 {
	return Float32x8{x.lo.Div(y.lo), x.hi.Div(y.hi)}
}

// Equal is the method of the vectors for amd64.
func (x Float32x8) Equal(y Float32x8) Mask32x8 {
	return Mask32x8{x.lo.Equal(y.lo), x.hi.Equal(y.hi)}
}

// GetHi returns the upper half.
func (x Float32x8) GetHi() Float32x4 {
	return Float32x4{x.hi}
}

// GetLo returns the lower half.
func (x Float32x8) GetLo() Float32x4 {
	return Float32x4{x.lo}
}

// Greater is the method of the vectors for amd64.
func (x Float32x8) Greater(y Float32x8) Mask32x8 {
	return Mask32x8{x.lo.Greater(y.lo), x.hi.Greater(y.hi)}
}

// GreaterEqual is the method of the vectors for amd64.
func (x Float32x8) GreaterEqual(y Float32x8) Mask32x8 {
	return Mask32x8{x.lo.GreaterEqual(y.lo), x.hi.GreaterEqual(y.hi)}
}

// IfElse is the method of the vectors for amd64.
func (x Float32x8) IfElse(mask Mask32x8, y Float32x8) Float32x8 {
	return Float32x8{x.lo.IfElse(mask.lo, y.lo), x.hi.IfElse(mask.hi, y.hi)}
}

// Less is the method of the vectors for amd64.
func (x Float32x8) Less(y Float32x8) Mask32x8 {
	return Mask32x8{x.lo.Less(y.lo), x.hi.Less(y.hi)}
}

// Masked is the method of the vectors for amd64.
func (x Float32x8) Masked(mask Mask32x8) Float32x8 {
	return Float32x8{x.lo.Masked(mask.lo), x.hi.Masked(mask.hi)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Float32x8) Max(y Float32x8) Float32x8 {
	return Float32x8{x.lo.IfElse(x.lo.Greater(y.lo), y.lo), x.hi.IfElse(x.hi.Greater(y.hi), y.hi)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Float32x8) Min(y Float32x8) Float32x8 {
	return Float32x8{x.lo.IfElse(x.lo.Less(y.lo), y.lo), x.hi.IfElse(x.hi.Less(y.hi), y.hi)}
}

// Mul is the method of the vectors for amd64.
func (x Float32x8) Mul(y Float32x8) Float32x8 {
	return Float32x8{x.lo.Mul(y.lo), x.hi.Mul(y.hi)}
}

// MulAdd is the method of the vectors for amd64.
func (x Float32x8) MulAdd(y, z Float32x8) Float32x8 {
	return Float32x8{x.lo.MulAdd(y.lo, z.lo), x.hi.MulAdd(y.hi, z.hi)}
}

// Permute returns the elements at the indices. They can come from both halves.
func (x Float32x8) Permute(indices Uint32x8) Float32x8 {
	low, high := permute(x.lo.ToBits(), x.hi.ToBits(), indices)
	return Float32x8{low.BitsToFloat32(), high.BitsToFloat32()}
}

// Round is the method of the vectors for amd64.
func (x Float32x8) Round() Float32x8 {
	return Float32x8{x.lo.Round(), x.hi.Round()}
}

// SetHi replaces the upper half.
func (x Float32x8) SetHi(y Float32x4) Float32x8 {
	return Float32x8{x.lo, y.v}
}

// SetLo replaces the lower half.
func (x Float32x8) SetLo(y Float32x4) Float32x8 {
	return Float32x8{y.v, x.hi}
}

// Sqrt is the method of the vectors for amd64.
func (x Float32x8) Sqrt() Float32x8 {
	return Float32x8{x.lo.Sqrt(), x.hi.Sqrt()}
}

// Store is the method of the vectors for amd64.
func (x Float32x8) Store(s []float32) {
	s = s[:8]
	x.lo.Store(s)
	x.hi.Store(s[4:])
}

// StoreArray is the method of the vectors for amd64.
func (x Float32x8) StoreArray(y *[8]float32) {
	x.lo.Store(y[:])
	x.hi.Store(y[4:])
}

// StorePart is the method of the vectors for amd64.
func (x Float32x8) StorePart(s []float32) int {
	if len(s) >= 8 {
		x.Store(s)
		return 8
	}
	var all [8]float32
	x.StoreArray(&all)
	return copy(s, all[:])
}

// Sub is the method of the vectors for amd64.
func (x Float32x8) Sub(y Float32x8) Float32x8 {
	return Float32x8{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Float32x8) ToBits() Uint32x8 {
	return Uint32x8{x.lo.ToBits(), x.hi.ToBits()}
}

// Add is the method of the vectors for amd64.
func (x Float64x4) Add(y Float64x4) Float64x4 {
	return Float64x4{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// ConcatAddPairsGrouped is the method of the vectors for amd64.
func (x Float64x4) ConcatAddPairsGrouped(y Float64x4) Float64x4 {
	return Float64x4{concatAddPairsFloat64x2(x.lo, y.lo), concatAddPairsFloat64x2(x.hi, y.hi)}
}

// ConvertToFloat32 is the method of the vectors for amd64.
func (x Float64x4) ConvertToFloat32() Float32x4 {
	return Float32x4{joinLow(convertToFloat32Float64x2(x.lo).ToBits(), convertToFloat32Float64x2(x.hi).ToBits()).BitsToFloat32()}
}

// ConvertToInt32 is the method of the vectors for amd64.
func (x Float64x4) ConvertToInt32() Int32x4 {
	return Int32x4{concatEvenInt32x4(lowIntegers(x.lo), lowIntegers(x.hi))}
}

// Floor is the method of the vectors for amd64.
func (x Float64x4) Floor() Float64x4 {
	return Float64x4{x.lo.Floor(), x.hi.Floor()}
}

// GetHi returns the upper half.
func (x Float64x4) GetHi() Float64x2 {
	return Float64x2{x.hi}
}

// GetLo returns the lower half.
func (x Float64x4) GetLo() Float64x2 {
	return Float64x2{x.lo}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Float64x4) Max(y Float64x4) Float64x4 {
	return Float64x4{x.lo.IfElse(x.lo.Greater(y.lo), y.lo), x.hi.IfElse(x.hi.Greater(y.hi), y.hi)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Float64x4) Min(y Float64x4) Float64x4 {
	return Float64x4{x.lo.IfElse(x.lo.Less(y.lo), y.lo), x.hi.IfElse(x.hi.Less(y.hi), y.hi)}
}

// Mul is the method of the vectors for amd64.
func (x Float64x4) Mul(y Float64x4) Float64x4 {
	return Float64x4{x.lo.Mul(y.lo), x.hi.Mul(y.hi)}
}

// MulAdd is the method of the vectors for amd64.
func (x Float64x4) MulAdd(y, z Float64x4) Float64x4 {
	return Float64x4{x.lo.MulAdd(y.lo, z.lo), x.hi.MulAdd(y.hi, z.hi)}
}

// Sqrt is the method of the vectors for amd64.
func (x Float64x4) Sqrt() Float64x4 {
	return Float64x4{x.lo.Sqrt(), x.hi.Sqrt()}
}

// Store is the method of the vectors for amd64.
func (x Float64x4) Store(s []float64) {
	s = s[:4]
	x.lo.Store(s)
	x.hi.Store(s[2:])
}

// StoreArray is the method of the vectors for amd64.
func (x Float64x4) StoreArray(y *[4]float64) {
	x.lo.Store(y[:])
	x.hi.Store(y[2:])
}

// StorePart is the method of the vectors for amd64.
func (x Float64x4) StorePart(s []float64) int {
	if len(s) >= 4 {
		x.Store(s)
		return 4
	}
	var all [4]float64
	x.StoreArray(&all)
	return copy(s, all[:])
}

// Sub is the method of the vectors for amd64.
func (x Float64x4) Sub(y Float64x4) Float64x4 {
	return Float64x4{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Float64x4) ToBits() Uint64x4 {
	return Uint64x4{x.lo.ToBits(), x.hi.ToBits()}
}

// Add is the method of the vectors for amd64.
func (x Int8x32) Add(y Int8x32) Int8x32 {
	return Int8x32{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Int8x32) AddSaturated(y Int8x32) Int8x32 {
	return Int8x32{x.lo.AddSaturated(y.lo), x.hi.AddSaturated(y.hi)}
}

// Store is the method of the vectors for amd64.
func (x Int8x32) Store(s []int8) {
	s = s[:32]
	x.lo.Store(s)
	x.hi.Store(s[16:])
}

// StoreArray is the method of the vectors for amd64.
func (x Int8x32) StoreArray(y *[32]int8) {
	x.lo.Store(y[:])
	x.hi.Store(y[16:])
}

// SubSaturated is the method of the vectors for amd64.
func (x Int8x32) SubSaturated(y Int8x32) Int8x32 {
	return Int8x32{x.lo.SubSaturated(y.lo), x.hi.SubSaturated(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Int8x32) ToBits() Uint8x32 {
	return Uint8x32{x.lo.ToBits(), x.hi.ToBits()}
}

// Abs is the method of the vectors for amd64.
func (x Int16x16) Abs() Int16x16 {
	return Int16x16{x.lo.Abs(), x.hi.Abs()}
}

// Add is the method of the vectors for amd64.
func (x Int16x16) Add(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Int16x16) AddSaturated(y Int16x16) Int16x16 {
	return Int16x16{x.lo.AddSaturated(y.lo), x.hi.AddSaturated(y.hi)}
}

// And is the method of the vectors for amd64.
func (x Int16x16) And(y Int16x16) Int16x16 {
	return Int16x16{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// AndNot is the method of the vectors for amd64.
func (x Int16x16) AndNot(y Int16x16) Int16x16 {
	return Int16x16{x.lo.AndNot(y.lo), x.hi.AndNot(y.hi)}
}

// AsInt32x8 is the method of the vectors for amd64.
func (x Int16x16) AsInt32x8() Int32x8 {
	return Int32x8{x.lo.ToBits().ReshapeToUint32s().BitsToInt32(), x.hi.ToBits().ReshapeToUint32s().BitsToInt32()}
}

// AsInt64x4 is the method of the vectors for amd64.
func (x Int16x16) AsInt64x4() Int64x4 {
	return Int64x4{x.lo.ToBits().ReshapeToUint64s().BitsToInt64(), x.hi.ToBits().ReshapeToUint64s().BitsToInt64()}
}

// AsInt8x32 is the method of the vectors for amd64.
func (x Int16x16) AsInt8x32() Int8x32 {
	return Int8x32{x.lo.ToBits().ReshapeToUint8s().BitsToInt8(), x.hi.ToBits().ReshapeToUint8s().BitsToInt8()}
}

// AsUint16x16 is the method of the vectors for amd64.
func (x Int16x16) AsUint16x16() Uint16x16 {
	return Uint16x16{x.lo.ToBits(), x.hi.ToBits()}
}

// AsUint32x8 is the method of the vectors for amd64.
func (x Int16x16) AsUint32x8() Uint32x8 {
	return Uint32x8{x.lo.ToBits().ReshapeToUint32s(), x.hi.ToBits().ReshapeToUint32s()}
}

// AsUint8x32 is the method of the vectors for amd64.
func (x Int16x16) AsUint8x32() Uint8x32 {
	return Uint8x32{x.lo.ToBits().ReshapeToUint8s(), x.hi.ToBits().ReshapeToUint8s()}
}

// DotProductPairs multiplies the elements and adds the products of adjacent elements.
func (x Int16x16) DotProductPairs(y Int16x16) Int32x8 {
	return Int32x8{Int16x8{x.lo}.DotProductPairs(Int16x8{y.lo}).v, Int16x8{x.hi}.DotProductPairs(Int16x8{y.hi}).v}
}

// Equal is the method of the vectors for amd64.
func (x Int16x16) Equal(y Int16x16) Mask16x16 {
	return Mask16x16{x.lo.Equal(y.lo), x.hi.Equal(y.hi)}
}

// GetHi returns the upper half.
func (x Int16x16) GetHi() Int16x8 {
	return Int16x8{x.hi}
}

// GetLo returns the lower half.
func (x Int16x16) GetLo() Int16x8 {
	return Int16x8{x.lo}
}

// Greater is the method of the vectors for amd64.
func (x Int16x16) Greater(y Int16x16) Mask16x16 {
	return Mask16x16{x.lo.Greater(y.lo), x.hi.Greater(y.hi)}
}

// GreaterEqual is the method of the vectors for amd64.
func (x Int16x16) GreaterEqual(y Int16x16) Mask16x16 {
	return Mask16x16{x.lo.GreaterEqual(y.lo), x.hi.GreaterEqual(y.hi)}
}

// IfElse is the method of the vectors for amd64.
func (x Int16x16) IfElse(mask Mask16x16, y Int16x16) Int16x16 {
	return Int16x16{x.lo.IfElse(mask.lo, y.lo), x.hi.IfElse(mask.hi, y.hi)}
}

// InterleaveHiGrouped is the method of the vectors for amd64.
func (x Int16x16) InterleaveHiGrouped(y Int16x16) Int16x16 {
	return Int16x16{interleaveHiInt16x8(x.lo, y.lo), interleaveHiInt16x8(x.hi, y.hi)}
}

// InterleaveLoGrouped is the method of the vectors for amd64.
func (x Int16x16) InterleaveLoGrouped(y Int16x16) Int16x16 {
	return Int16x16{interleaveLoInt16x8(x.lo, y.lo), interleaveLoInt16x8(x.hi, y.hi)}
}

// IsZero tells if all bits are zero.
func (x Int16x16) IsZero() bool {
	all := x.lo.Or(x.hi).ToBits().ReshapeToUint64s()
	return all.GetElem(0)|all.GetElem(1) == 0
}

// Less is the method of the vectors for amd64.
func (x Int16x16) Less(y Int16x16) Mask16x16 {
	return Mask16x16{x.lo.Less(y.lo), x.hi.Less(y.hi)}
}

// Masked is the method of the vectors for amd64.
func (x Int16x16) Masked(mask Mask16x16) Int16x16 {
	return Int16x16{x.lo.Masked(mask.lo), x.hi.Masked(mask.hi)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Int16x16) Max(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Max(y.lo), x.hi.Max(y.hi)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Int16x16) Min(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Min(y.lo), x.hi.Min(y.hi)}
}

// Mul is the method of the vectors for amd64.
func (x Int16x16) Mul(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Mul(y.lo), x.hi.Mul(y.hi)}
}

// MulHigh returns the upper 16 bits of the products.
func (x Int16x16) MulHigh(y Int16x16) Int16x16 {
	return Int16x16{Int16x8{x.lo}.MulHigh(Int16x8{y.lo}).v, Int16x8{x.hi}.MulHigh(Int16x8{y.hi}).v}
}

// MulSign multiplies x by the sign of y, which is -1, 0 or 1.
func (x Int16x16) MulSign(y Int16x16) Int16x16 {
	return Int16x16{Int16x8{x.lo}.MulSign(Int16x8{y.lo}).v, Int16x8{x.hi}.MulSign(Int16x8{y.hi}).v}
}

// Neg is the method of the vectors for amd64.
func (x Int16x16) Neg() Int16x16 {
	return Int16x16{x.lo.Neg(), x.hi.Neg()}
}

// Or is the method of the vectors for amd64.
func (x Int16x16) Or(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// SetHi replaces the upper half.
func (x Int16x16) SetHi(y Int16x8) Int16x16 {
	return Int16x16{x.lo, y.v}
}

// SetLo replaces the lower half.
func (x Int16x16) SetLo(y Int16x8) Int16x16 {
	return Int16x16{y.v, x.hi}
}

// ShiftAllLeft is the method of the vectors for amd64.
func (x Int16x16) ShiftAllLeft(shift uint64) Int16x16 {
	return Int16x16{x.lo.ShiftAllLeft(shift), x.hi.ShiftAllLeft(shift)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Int16x16) ShiftAllRight(shift uint64) Int16x16 {
	return Int16x16{x.lo.ShiftAllRight(shift), x.hi.ShiftAllRight(shift)}
}

// Store is the method of the vectors for amd64.
func (x Int16x16) Store(s []int16) {
	s = s[:16]
	x.lo.Store(s)
	x.hi.Store(s[8:])
}

// StoreArray is the method of the vectors for amd64.
func (x Int16x16) StoreArray(y *[16]int16) {
	x.lo.Store(y[:])
	x.hi.Store(y[8:])
}

// Sub is the method of the vectors for amd64.
func (x Int16x16) Sub(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// SubSaturated is the method of the vectors for amd64.
func (x Int16x16) SubSaturated(y Int16x16) Int16x16 {
	return Int16x16{x.lo.SubSaturated(y.lo), x.hi.SubSaturated(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Int16x16) ToBits() Uint16x16 {
	return Uint16x16{x.lo.ToBits(), x.hi.ToBits()}
}

// Xor is the method of the vectors for amd64.
func (x Int16x16) Xor(y Int16x16) Int16x16 {
	return Int16x16{x.lo.Xor(y.lo), x.hi.Xor(y.hi)}
}

// Abs is the method of the vectors for amd64.
func (x Int32x8) Abs() Int32x8 {
	return Int32x8{x.lo.Abs(), x.hi.Abs()}
}

// Add is the method of the vectors for amd64.
func (x Int32x8) Add(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// And is the method of the vectors for amd64.
func (x Int32x8) And(y Int32x8) Int32x8 {
	return Int32x8{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// AndNot is the method of the vectors for amd64.
func (x Int32x8) AndNot(y Int32x8) Int32x8 {
	return Int32x8{x.lo.AndNot(y.lo), x.hi.AndNot(y.hi)}
}

// AsFloat32x8 is the method of the vectors for amd64.
func (x Int32x8) AsFloat32x8() Float32x8 {
	return Float32x8{x.lo.ToBits().BitsToFloat32(), x.hi.ToBits().BitsToFloat32()}
}

// AsInt16x16 is the method of the vectors for amd64.
func (x Int32x8) AsInt16x16() Int16x16 {
	return Int16x16{x.lo.ToBits().ReshapeToUint16s().BitsToInt16(), x.hi.ToBits().ReshapeToUint16s().BitsToInt16()}
}

// AsInt64x4 is the method of the vectors for amd64.
func (x Int32x8) AsInt64x4() Int64x4 {
	return Int64x4{x.lo.ToBits().ReshapeToUint64s().BitsToInt64(), x.hi.ToBits().ReshapeToUint64s().BitsToInt64()}
}

// AsUint32x8 is the method of the vectors for amd64.
func (x Int32x8) AsUint32x8() Uint32x8 {
	return Uint32x8{x.lo.ToBits(), x.hi.ToBits()}
}

// AsUint64x4 is the method of the vectors for amd64.
func (x Int32x8) AsUint64x4() Uint64x4 {
	return Uint64x4{x.lo.ToBits().ReshapeToUint64s(), x.hi.ToBits().ReshapeToUint64s()}
}

// AsUint8x32 is the method of the vectors for amd64.
func (x Int32x8) AsUint8x32() Uint8x32 {
	return Uint8x32{x.lo.ToBits().ReshapeToUint8s(), x.hi.ToBits().ReshapeToUint8s()}
}

// ConcatAddPairsGrouped is the method of the vectors for amd64.
func (x Int32x8) ConcatAddPairsGrouped(y Int32x8) Int32x8 {
	return Int32x8{concatAddPairsInt32x4(x.lo, y.lo), concatAddPairsInt32x4(x.hi, y.hi)}
}

// ConcatPermute128Scalars returns two halves. The indices 0 and 1 select the halves of x, and 2 and 3 the halves of y.
func (x Int32x8) ConcatPermute128Scalars(lo, hi uint8, y Int32x8) Int32x8 {
	halves := func(i uint8) archsimd.Int32x4 {
		switch i {
		case 0:
			return x.lo
		case 1:
			return x.hi
		case 2:
			return y.lo
		}
		return y.hi
	}
	return Int32x8{halves(lo), halves(hi)}
}

// ConcatPermuteScalarsGrouped is the method ConcatPermuteScalars for each half.
func (x Int32x8) ConcatPermuteScalarsGrouped(a, b, c, d uint8, y Int32x8) Int32x8 {
	order := uint16(a)<<12 | uint16(b)<<8 | uint16(c)<<4 | uint16(d)
	return Int32x8{shuffle(x.lo.ToBits(), y.lo.ToBits(), order).BitsToInt32(), shuffle(x.hi.ToBits(), y.hi.ToBits(), order).BitsToInt32()}
}

// ConvertToFloat32 is the method of the vectors for amd64.
func (x Int32x8) ConvertToFloat32() Float32x8 {
	return Float32x8{Int32x4{x.lo}.ConvertToFloat32().v, Int32x4{x.hi}.ConvertToFloat32().v}
}

// Equal is the method of the vectors for amd64.
func (x Int32x8) Equal(y Int32x8) Mask32x8 {
	return Mask32x8{x.lo.Equal(y.lo), x.hi.Equal(y.hi)}
}

// GetHi returns the upper half.
func (x Int32x8) GetHi() Int32x4 {
	return Int32x4{x.hi}
}

// GetLo returns the lower half.
func (x Int32x8) GetLo() Int32x4 {
	return Int32x4{x.lo}
}

// Greater is the method of the vectors for amd64.
func (x Int32x8) Greater(y Int32x8) Mask32x8 {
	return Mask32x8{x.lo.Greater(y.lo), x.hi.Greater(y.hi)}
}

// GreaterEqual is the method of the vectors for amd64.
func (x Int32x8) GreaterEqual(y Int32x8) Mask32x8 {
	return Mask32x8{x.lo.GreaterEqual(y.lo), x.hi.GreaterEqual(y.hi)}
}

// IfElse is the method of the vectors for amd64.
func (x Int32x8) IfElse(mask Mask32x8, y Int32x8) Int32x8 {
	return Int32x8{x.lo.IfElse(mask.lo, y.lo), x.hi.IfElse(mask.hi, y.hi)}
}

// InterleaveHiGrouped is the method of the vectors for amd64.
func (x Int32x8) InterleaveHiGrouped(y Int32x8) Int32x8 {
	return Int32x8{interleaveHiInt32x4(x.lo, y.lo), interleaveHiInt32x4(x.hi, y.hi)}
}

// InterleaveLoGrouped is the method of the vectors for amd64.
func (x Int32x8) InterleaveLoGrouped(y Int32x8) Int32x8 {
	return Int32x8{interleaveLoInt32x4(x.lo, y.lo), interleaveLoInt32x4(x.hi, y.hi)}
}

// Less is the method of the vectors for amd64.
func (x Int32x8) Less(y Int32x8) Mask32x8 {
	return Mask32x8{x.lo.Less(y.lo), x.hi.Less(y.hi)}
}

// Masked is the method of the vectors for amd64.
func (x Int32x8) Masked(mask Mask32x8) Int32x8 {
	return Int32x8{x.lo.Masked(mask.lo), x.hi.Masked(mask.hi)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Int32x8) Max(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Max(y.lo), x.hi.Max(y.hi)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Int32x8) Min(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Min(y.lo), x.hi.Min(y.hi)}
}

// Mul is the method of the vectors for amd64.
func (x Int32x8) Mul(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Mul(y.lo), x.hi.Mul(y.hi)}
}

// MulSign multiplies x by the sign of y, which is -1, 0 or 1.
func (x Int32x8) MulSign(y Int32x8) Int32x8 {
	return Int32x8{Int32x4{x.lo}.MulSign(Int32x4{y.lo}).v, Int32x4{x.hi}.MulSign(Int32x4{y.hi}).v}
}

// MulWidenEven multiplies the elements with an even index. The products have two times the bits.
func (x Int32x8) MulWidenEven(y Int32x8) Int64x4 {
	return Int64x4{Int32x4{x.lo}.MulWidenEven(Int32x4{y.lo}).v, Int32x4{x.hi}.MulWidenEven(Int32x4{y.hi}).v}
}

// Neg is the method of the vectors for amd64.
func (x Int32x8) Neg() Int32x8 {
	return Int32x8{x.lo.Neg(), x.hi.Neg()}
}

// Or is the method of the vectors for amd64.
func (x Int32x8) Or(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// Permute returns the elements at the indices. They can come from both halves.
func (x Int32x8) Permute(indices Uint32x8) Int32x8 {
	low, high := permute(x.lo.ToBits(), x.hi.ToBits(), indices)
	return Int32x8{low.BitsToInt32(), high.BitsToInt32()}
}

// PermuteScalarsGrouped is the method PermuteScalars for each half.
func (x Int32x8) PermuteScalarsGrouped(a, b, c, d uint8) Int32x8 {
	return x.ConcatPermuteScalarsGrouped(a, b, c, d, x)
}

// SaturateToInt16ConcatGrouped is the method of the vectors for amd64.
func (x Int32x8) SaturateToInt16ConcatGrouped(y Int32x8) Int16x16 {
	return Int16x16{Int32x4{x.lo}.SaturateToInt16Concat(Int32x4{y.lo}).v, Int32x4{x.hi}.SaturateToInt16Concat(Int32x4{y.hi}).v}
}

// SaturateToUint16ConcatGrouped is the method of the vectors for amd64.
func (x Int32x8) SaturateToUint16ConcatGrouped(y Int32x8) Uint16x16 {
	return Uint16x16{Int32x4{x.lo}.SaturateToUint16Concat(Int32x4{y.lo}).v, Int32x4{x.hi}.SaturateToUint16Concat(Int32x4{y.hi}).v}
}

// SetHi replaces the upper half.
func (x Int32x8) SetHi(y Int32x4) Int32x8 {
	return Int32x8{x.lo, y.v}
}

// SetLo replaces the lower half.
func (x Int32x8) SetLo(y Int32x4) Int32x8 {
	return Int32x8{y.v, x.hi}
}

// ShiftAllLeft is the method of the vectors for amd64.
func (x Int32x8) ShiftAllLeft(shift uint64) Int32x8 {
	return Int32x8{x.lo.ShiftAllLeft(shift), x.hi.ShiftAllLeft(shift)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Int32x8) ShiftAllRight(shift uint64) Int32x8 {
	return Int32x8{x.lo.ShiftAllRight(shift), x.hi.ShiftAllRight(shift)}
}

// ShiftLeft shifts each element to the left by the number of bits in the same element of shift. The largest number is 127.
func (x Int32x8) ShiftLeft(shift Uint32x8) Int32x8 {
	return Int32x8{shiftLeftInt32x4(x.lo, shift.lo), shiftLeftInt32x4(x.hi, shift.hi)}
}

// ShiftRight shifts each element to the right by the number of bits in the same element of shift. The largest number is 127.
func (x Int32x8) ShiftRight(shift Uint32x8) Int32x8 {
	return Int32x8{shiftRightInt32x4(x.lo, shift.lo), shiftRightInt32x4(x.hi, shift.hi)}
}

// Store is the method of the vectors for amd64.
func (x Int32x8) Store(s []int32) {
	s = s[:8]
	x.lo.Store(s)
	x.hi.Store(s[4:])
}

// StoreArray is the method of the vectors for amd64.
func (x Int32x8) StoreArray(y *[8]int32) {
	x.lo.Store(y[:])
	x.hi.Store(y[4:])
}

// Sub is the method of the vectors for amd64.
func (x Int32x8) Sub(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Int32x8) ToBits() Uint32x8 {
	return Uint32x8{x.lo.ToBits(), x.hi.ToBits()}
}

// ToMask returns a mask with the elements that are not zero.
func (x Int32x8) ToMask() Mask32x8 {
	return Mask32x8{x.lo.ToMask(), x.hi.ToMask()}
}

// Xor is the method of the vectors for amd64.
func (x Int32x8) Xor(y Int32x8) Int32x8 {
	return Int32x8{x.lo.Xor(y.lo), x.hi.Xor(y.hi)}
}

// Add is the method of the vectors for amd64.
func (x Int64x4) Add(y Int64x4) Int64x4 {
	return Int64x4{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// AsInt16x16 is the method of the vectors for amd64.
func (x Int64x4) AsInt16x16() Int16x16 {
	return Int16x16{x.lo.ToBits().ReshapeToUint16s().BitsToInt16(), x.hi.ToBits().ReshapeToUint16s().BitsToInt16()}
}

// AsInt32x8 is the method of the vectors for amd64.
func (x Int64x4) AsInt32x8() Int32x8 {
	return Int32x8{x.lo.ToBits().ReshapeToUint32s().BitsToInt32(), x.hi.ToBits().ReshapeToUint32s().BitsToInt32()}
}

// AsUint64x4 is the method of the vectors for amd64.
func (x Int64x4) AsUint64x4() Uint64x4 {
	return Uint64x4{x.lo.ToBits(), x.hi.ToBits()}
}

// GetHi returns the upper half.
func (x Int64x4) GetHi() Int64x2 {
	return Int64x2{x.hi}
}

// GetLo returns the lower half.
func (x Int64x4) GetLo() Int64x2 {
	return Int64x2{x.lo}
}

// Greater is the method of the vectors for amd64.
func (x Int64x4) Greater(y Int64x4) Mask64x4 {
	return Mask64x4{x.lo.Greater(y.lo), x.hi.Greater(y.hi)}
}

// IfElse is the method of the vectors for amd64.
func (x Int64x4) IfElse(mask Mask64x4, y Int64x4) Int64x4 {
	return Int64x4{x.lo.IfElse(mask.lo, y.lo), x.hi.IfElse(mask.hi, y.hi)}
}

// InterleaveHiGrouped is the method of the vectors for amd64.
func (x Int64x4) InterleaveHiGrouped(y Int64x4) Int64x4 {
	return Int64x4{interleaveHiInt64x2(x.lo, y.lo), interleaveHiInt64x2(x.hi, y.hi)}
}

// InterleaveLoGrouped is the method of the vectors for amd64.
func (x Int64x4) InterleaveLoGrouped(y Int64x4) Int64x4 {
	return Int64x4{interleaveLoInt64x2(x.lo, y.lo), interleaveLoInt64x2(x.hi, y.hi)}
}

// Store is the method of the vectors for amd64.
func (x Int64x4) Store(s []int64) {
	s = s[:4]
	x.lo.Store(s)
	x.hi.Store(s[2:])
}

// StoreArray is the method of the vectors for amd64.
func (x Int64x4) StoreArray(y *[4]int64) {
	x.lo.Store(y[:])
	x.hi.Store(y[2:])
}

// Sub is the method of the vectors for amd64.
func (x Int64x4) Sub(y Int64x4) Int64x4 {
	return Int64x4{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Int64x4) ToBits() Uint64x4 {
	return Uint64x4{x.lo.ToBits(), x.hi.ToBits()}
}

// ToInt8x32 is the method of the vectors for amd64.
func (x Mask8x32) ToInt8x32() Int8x32 {
	return Int8x32{x.lo.ToInt8x16(), x.hi.ToInt8x16()}
}

// And is the method of the vectors for amd64.
func (x Mask16x16) And(y Mask16x16) Mask16x16 {
	return Mask16x16{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// ToInt16x16 is the method of the vectors for amd64.
func (x Mask16x16) ToInt16x16() Int16x16 {
	return Int16x16{x.lo.ToInt16x8(), x.hi.ToInt16x8()}
}

// And is the method of the vectors for amd64.
func (x Mask32x8) And(y Mask32x8) Mask32x8 {
	return Mask32x8{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// Or is the method of the vectors for amd64.
func (x Mask32x8) Or(y Mask32x8) Mask32x8 {
	return Mask32x8{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// ToBits is the method of the vectors for amd64.
func (x Mask32x8) ToBits() uint8 {
	return Mask32x4{x.lo}.ToBits() | Mask32x4{x.hi}.ToBits()<<4
}

// ToInt32x8 is the method of the vectors for amd64.
func (x Mask32x8) ToInt32x8() Int32x8 {
	return Int32x8{x.lo.ToInt32x4(), x.hi.ToInt32x4()}
}

// Add is the method of the vectors for amd64.
func (x Uint8x32) Add(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Uint8x32) AddSaturated(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.AddSaturated(y.lo), x.hi.AddSaturated(y.hi)}
}

// And is the method of the vectors for amd64.
func (x Uint8x32) And(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// AsInt16x16 is the method of the vectors for amd64.
func (x Uint8x32) AsInt16x16() Int16x16 {
	return Int16x16{x.lo.ReshapeToUint16s().BitsToInt16(), x.hi.ReshapeToUint16s().BitsToInt16()}
}

// AsInt32x8 is the method of the vectors for amd64.
func (x Uint8x32) AsInt32x8() Int32x8 {
	return Int32x8{x.lo.ReshapeToUint32s().BitsToInt32(), x.hi.ReshapeToUint32s().BitsToInt32()}
}

// AsInt8x32 is the method of the vectors for amd64.
func (x Uint8x32) AsInt8x32() Int8x32 {
	return Int8x32{x.lo.BitsToInt8(), x.hi.BitsToInt8()}
}

// AsUint16x16 is the method of the vectors for amd64.
func (x Uint8x32) AsUint16x16() Uint16x16 {
	return Uint16x16{x.lo.ReshapeToUint16s(), x.hi.ReshapeToUint16s()}
}

// AsUint32x8 is the method of the vectors for amd64.
func (x Uint8x32) AsUint32x8() Uint32x8 {
	return Uint32x8{x.lo.ReshapeToUint32s(), x.hi.ReshapeToUint32s()}
}

// AsUint64x4 is the method of the vectors for amd64.
func (x Uint8x32) AsUint64x4() Uint64x4 {
	return Uint64x4{x.lo.ReshapeToUint64s(), x.hi.ReshapeToUint64s()}
}

// Average is the method of the vectors for amd64.
func (x Uint8x32) Average(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Average(y.lo), x.hi.Average(y.hi)}
}

// BitsToInt8 is the method of the vectors for amd64.
func (x Uint8x32) BitsToInt8() Int8x32 {
	return Int8x32{x.lo.BitsToInt8(), x.hi.BitsToInt8()}
}

// ConcatShiftBytesRightGrouped is the method of the vectors for amd64.
func (x Uint8x32) ConcatShiftBytesRightGrouped(y Uint8x32, shift uint64) Uint8x32 {
	return Uint8x32{concatShiftBytesRightUint8x16(x.lo, y.lo, shift), concatShiftBytesRightUint8x16(x.hi, y.hi, shift)}
}

// DotProductPairsSaturated multiplies the elements, adds the products of adjacent elements and limits the sums.
func (x Uint8x32) DotProductPairsSaturated(y Int8x32) Int16x16 {
	return Int16x16{Uint8x16{x.lo}.DotProductPairsSaturated(Int8x16{y.lo}).v, Uint8x16{x.hi}.DotProductPairsSaturated(Int8x16{y.hi}).v}
}

// Equal is the method of the vectors for amd64.
func (x Uint8x32) Equal(y Uint8x32) Mask8x32 {
	return Mask8x32{x.lo.Equal(y.lo), x.hi.Equal(y.hi)}
}

// GetHi returns the upper half.
func (x Uint8x32) GetHi() Uint8x16 {
	return Uint8x16{x.hi}
}

// GetLo returns the lower half.
func (x Uint8x32) GetLo() Uint8x16 {
	return Uint8x16{x.lo}
}

// IfElse is the method of the vectors for amd64.
func (x Uint8x32) IfElse(mask Mask8x32, y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.IfElse(mask.lo, y.lo), x.hi.IfElse(mask.hi, y.hi)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint8x32) Max(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Max(y.lo), x.hi.Max(y.hi)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint8x32) Min(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Min(y.lo), x.hi.Min(y.hi)}
}

// Not is the method of the vectors for amd64.
func (x Uint8x32) Not() Uint8x32 {
	return Uint8x32{x.lo.Not(), x.hi.Not()}
}

// Or is the method of the vectors for amd64.
func (x Uint8x32) Or(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// PermuteOrZeroGrouped is the method PermuteOrZero for each half.
func (x Uint8x32) PermuteOrZeroGrouped(indices Int8x32) Uint8x32 {
	used := archsimd.BroadcastUint8x16(0x8F)
	return Uint8x32{lookupOrZeroUint8x16(x.lo, indices.lo.ToBits().And(used)), lookupOrZeroUint8x16(x.hi, indices.hi.ToBits().And(used))}
}

// ReshapeToUint16s is the method of the vectors for amd64.
func (x Uint8x32) ReshapeToUint16s() Uint16x16 {
	return Uint16x16{x.lo.ReshapeToUint16s(), x.hi.ReshapeToUint16s()}
}

// ReshapeToUint32s is the method of the vectors for amd64.
func (x Uint8x32) ReshapeToUint32s() Uint32x8 {
	return Uint32x8{x.lo.ReshapeToUint32s(), x.hi.ReshapeToUint32s()}
}

// ReshapeToUint64s is the method of the vectors for amd64.
func (x Uint8x32) ReshapeToUint64s() Uint64x4 {
	return Uint64x4{x.lo.ReshapeToUint64s(), x.hi.ReshapeToUint64s()}
}

// SetHi replaces the upper half.
func (x Uint8x32) SetHi(y Uint8x16) Uint8x32 {
	return Uint8x32{x.lo, y.v}
}

// SetLo replaces the lower half.
func (x Uint8x32) SetLo(y Uint8x16) Uint8x32 {
	return Uint8x32{y.v, x.hi}
}

// Store is the method of the vectors for amd64.
func (x Uint8x32) Store(s []uint8) {
	s = s[:32]
	x.lo.Store(s)
	x.hi.Store(s[16:])
}

// StoreArray is the method of the vectors for amd64.
func (x Uint8x32) StoreArray(y *[32]uint8) {
	x.lo.Store(y[:])
	x.hi.Store(y[16:])
}

// Sub is the method of the vectors for amd64.
func (x Uint8x32) Sub(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// SubSaturated is the method of the vectors for amd64.
func (x Uint8x32) SubSaturated(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.SubSaturated(y.lo), x.hi.SubSaturated(y.hi)}
}

// SumOf8AbsDiff adds the absolute differences of each group of 8 bytes.
func (x Uint8x32) SumOf8AbsDiff(y Uint8x32) Uint64x4 {
	return Uint64x4{Uint8x16{x.lo}.SumOf8AbsDiff(Uint8x16{y.lo}).v, Uint8x16{x.hi}.SumOf8AbsDiff(Uint8x16{y.hi}).v}
}

// Xor is the method of the vectors for amd64.
func (x Uint8x32) Xor(y Uint8x32) Uint8x32 {
	return Uint8x32{x.lo.Xor(y.lo), x.hi.Xor(y.hi)}
}

// Add is the method of the vectors for amd64.
func (x Uint16x16) Add(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// AddSaturated is the method of the vectors for amd64.
func (x Uint16x16) AddSaturated(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.AddSaturated(y.lo), x.hi.AddSaturated(y.hi)}
}

// And is the method of the vectors for amd64.
func (x Uint16x16) And(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// AndNot is the method of the vectors for amd64.
func (x Uint16x16) AndNot(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.AndNot(y.lo), x.hi.AndNot(y.hi)}
}

// AsInt16x16 is the method of the vectors for amd64.
func (x Uint16x16) AsInt16x16() Int16x16 {
	return Int16x16{x.lo.BitsToInt16(), x.hi.BitsToInt16()}
}

// AsInt8x32 is the method of the vectors for amd64.
func (x Uint16x16) AsInt8x32() Int8x32 {
	return Int8x32{x.lo.ReshapeToUint8s().BitsToInt8(), x.hi.ReshapeToUint8s().BitsToInt8()}
}

// AsUint8x32 is the method of the vectors for amd64.
func (x Uint16x16) AsUint8x32() Uint8x32 {
	return Uint8x32{x.lo.ReshapeToUint8s(), x.hi.ReshapeToUint8s()}
}

// Average is the method of the vectors for amd64.
func (x Uint16x16) Average(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Average(y.lo), x.hi.Average(y.hi)}
}

// BitsToInt16 is the method of the vectors for amd64.
func (x Uint16x16) BitsToInt16() Int16x16 {
	return Int16x16{x.lo.BitsToInt16(), x.hi.BitsToInt16()}
}

// GetHi returns the upper half.
func (x Uint16x16) GetHi() Uint16x8 {
	return Uint16x8{x.hi}
}

// GetLo returns the lower half.
func (x Uint16x16) GetLo() Uint16x8 {
	return Uint16x8{x.lo}
}

// Masked is the method of the vectors for amd64.
func (x Uint16x16) Masked(mask Mask16x16) Uint16x16 {
	return Uint16x16{x.lo.Masked(mask.lo), x.hi.Masked(mask.hi)}
}

// Max returns the larger elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint16x16) Max(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Max(y.lo), x.hi.Max(y.hi)}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint16x16) Min(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Min(y.lo), x.hi.Min(y.hi)}
}

// Mul is the method of the vectors for amd64.
func (x Uint16x16) Mul(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Mul(y.lo), x.hi.Mul(y.hi)}
}

// MulHigh returns the upper 16 bits of the products.
func (x Uint16x16) MulHigh(y Uint16x16) Uint16x16 {
	return Uint16x16{Uint16x8{x.lo}.MulHigh(Uint16x8{y.lo}).v, Uint16x8{x.hi}.MulHigh(Uint16x8{y.hi}).v}
}

// NotEqual is the method of the vectors for amd64.
func (x Uint16x16) NotEqual(y Uint16x16) Mask16x16 {
	return Mask16x16{x.lo.NotEqual(y.lo), x.hi.NotEqual(y.hi)}
}

// Or is the method of the vectors for amd64.
func (x Uint16x16) Or(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// ReshapeToUint32s is the method of the vectors for amd64.
func (x Uint16x16) ReshapeToUint32s() Uint32x8 {
	return Uint32x8{x.lo.ReshapeToUint32s(), x.hi.ReshapeToUint32s()}
}

// ReshapeToUint64s is the method of the vectors for amd64.
func (x Uint16x16) ReshapeToUint64s() Uint64x4 {
	return Uint64x4{x.lo.ReshapeToUint64s(), x.hi.ReshapeToUint64s()}
}

// ReshapeToUint8s is the method of the vectors for amd64.
func (x Uint16x16) ReshapeToUint8s() Uint8x32 {
	return Uint8x32{x.lo.ReshapeToUint8s(), x.hi.ReshapeToUint8s()}
}

// SetHi replaces the upper half.
func (x Uint16x16) SetHi(y Uint16x8) Uint16x16 {
	return Uint16x16{x.lo, y.v}
}

// SetLo replaces the lower half.
func (x Uint16x16) SetLo(y Uint16x8) Uint16x16 {
	return Uint16x16{y.v, x.hi}
}

// ShiftAllLeft is the method of the vectors for amd64.
func (x Uint16x16) ShiftAllLeft(shift uint64) Uint16x16 {
	return Uint16x16{x.lo.ShiftAllLeft(shift), x.hi.ShiftAllLeft(shift)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Uint16x16) ShiftAllRight(shift uint64) Uint16x16 {
	return Uint16x16{x.lo.ShiftAllRight(shift), x.hi.ShiftAllRight(shift)}
}

// Store is the method of the vectors for amd64.
func (x Uint16x16) Store(s []uint16) {
	s = s[:16]
	x.lo.Store(s)
	x.hi.Store(s[8:])
}

// StoreArray is the method of the vectors for amd64.
func (x Uint16x16) StoreArray(y *[16]uint16) {
	x.lo.Store(y[:])
	x.hi.Store(y[8:])
}

// Sub is the method of the vectors for amd64.
func (x Uint16x16) Sub(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// SubSaturated is the method of the vectors for amd64.
func (x Uint16x16) SubSaturated(y Uint16x16) Uint16x16 {
	return Uint16x16{x.lo.SubSaturated(y.lo), x.hi.SubSaturated(y.hi)}
}

// Add is the method of the vectors for amd64.
func (x Uint32x8) Add(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// And is the method of the vectors for amd64.
func (x Uint32x8) And(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// AsInt16x16 is the method of the vectors for amd64.
func (x Uint32x8) AsInt16x16() Int16x16 {
	return Int16x16{x.lo.ReshapeToUint16s().BitsToInt16(), x.hi.ReshapeToUint16s().BitsToInt16()}
}

// AsInt32x8 is the method of the vectors for amd64.
func (x Uint32x8) AsInt32x8() Int32x8 {
	return Int32x8{x.lo.BitsToInt32(), x.hi.BitsToInt32()}
}

// AsUint64x4 is the method of the vectors for amd64.
func (x Uint32x8) AsUint64x4() Uint64x4 {
	return Uint64x4{x.lo.ReshapeToUint64s(), x.hi.ReshapeToUint64s()}
}

// AsUint8x32 is the method of the vectors for amd64.
func (x Uint32x8) AsUint8x32() Uint8x32 {
	return Uint8x32{x.lo.ReshapeToUint8s(), x.hi.ReshapeToUint8s()}
}

// BitsToFloat32 is the method of the vectors for amd64.
func (x Uint32x8) BitsToFloat32() Float32x8 {
	return Float32x8{x.lo.BitsToFloat32(), x.hi.BitsToFloat32()}
}

// BitsToInt32 is the method of the vectors for amd64.
func (x Uint32x8) BitsToInt32() Int32x8 {
	return Int32x8{x.lo.BitsToInt32(), x.hi.BitsToInt32()}
}

// GetHi returns the upper half.
func (x Uint32x8) GetHi() Uint32x4 {
	return Uint32x4{x.hi}
}

// GetLo returns the lower half.
func (x Uint32x8) GetLo() Uint32x4 {
	return Uint32x4{x.lo}
}

// Min returns the smaller elements. If a floating-point value is not a number, the result is the element of y.
func (x Uint32x8) Min(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.Min(y.lo), x.hi.Min(y.hi)}
}

// Mul is the method of the vectors for amd64.
func (x Uint32x8) Mul(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.Mul(y.lo), x.hi.Mul(y.hi)}
}

// MulWidenEven multiplies the elements with an even index. The products have two times the bits.
func (x Uint32x8) MulWidenEven(y Uint32x8) Uint64x4 {
	return Uint64x4{Uint32x4{x.lo}.MulWidenEven(Uint32x4{y.lo}).v, Uint32x4{x.hi}.MulWidenEven(Uint32x4{y.hi}).v}
}

// Or is the method of the vectors for amd64.
func (x Uint32x8) Or(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// Permute returns the elements at the indices. They can come from both halves.
func (x Uint32x8) Permute(indices Uint32x8) Uint32x8 {
	low, high := permute(x.lo, x.hi, indices)
	return Uint32x8{low, high}
}

// ReshapeToUint16s is the method of the vectors for amd64.
func (x Uint32x8) ReshapeToUint16s() Uint16x16 {
	return Uint16x16{x.lo.ReshapeToUint16s(), x.hi.ReshapeToUint16s()}
}

// ReshapeToUint64s is the method of the vectors for amd64.
func (x Uint32x8) ReshapeToUint64s() Uint64x4 {
	return Uint64x4{x.lo.ReshapeToUint64s(), x.hi.ReshapeToUint64s()}
}

// ReshapeToUint8s is the method of the vectors for amd64.
func (x Uint32x8) ReshapeToUint8s() Uint8x32 {
	return Uint8x32{x.lo.ReshapeToUint8s(), x.hi.ReshapeToUint8s()}
}

// ShiftAllLeft is the method of the vectors for amd64.
func (x Uint32x8) ShiftAllLeft(shift uint64) Uint32x8 {
	return Uint32x8{x.lo.ShiftAllLeft(shift), x.hi.ShiftAllLeft(shift)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Uint32x8) ShiftAllRight(shift uint64) Uint32x8 {
	return Uint32x8{x.lo.ShiftAllRight(shift), x.hi.ShiftAllRight(shift)}
}

// ShiftRight shifts each element to the right by the number of bits in the same element of shift. The largest number is 127.
func (x Uint32x8) ShiftRight(shift Uint32x8) Uint32x8 {
	return Uint32x8{shiftRightUint32x4(x.lo, shift.lo), shiftRightUint32x4(x.hi, shift.hi)}
}

// Store is the method of the vectors for amd64.
func (x Uint32x8) Store(s []uint32) {
	s = s[:8]
	x.lo.Store(s)
	x.hi.Store(s[4:])
}

// StoreArray is the method of the vectors for amd64.
func (x Uint32x8) StoreArray(y *[8]uint32) {
	x.lo.Store(y[:])
	x.hi.Store(y[4:])
}

// Sub is the method of the vectors for amd64.
func (x Uint32x8) Sub(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}

// Xor is the method of the vectors for amd64.
func (x Uint32x8) Xor(y Uint32x8) Uint32x8 {
	return Uint32x8{x.lo.Xor(y.lo), x.hi.Xor(y.hi)}
}

// Add is the method of the vectors for amd64.
func (x Uint64x4) Add(y Uint64x4) Uint64x4 {
	return Uint64x4{x.lo.Add(y.lo), x.hi.Add(y.hi)}
}

// And is the method of the vectors for amd64.
func (x Uint64x4) And(y Uint64x4) Uint64x4 {
	return Uint64x4{x.lo.And(y.lo), x.hi.And(y.hi)}
}

// AsInt16x16 is the method of the vectors for amd64.
func (x Uint64x4) AsInt16x16() Int16x16 {
	return Int16x16{x.lo.ReshapeToUint16s().BitsToInt16(), x.hi.ReshapeToUint16s().BitsToInt16()}
}

// AsInt32x8 is the method of the vectors for amd64.
func (x Uint64x4) AsInt32x8() Int32x8 {
	return Int32x8{x.lo.ReshapeToUint32s().BitsToInt32(), x.hi.ReshapeToUint32s().BitsToInt32()}
}

// AsInt64x4 is the method of the vectors for amd64.
func (x Uint64x4) AsInt64x4() Int64x4 {
	return Int64x4{x.lo.BitsToInt64(), x.hi.BitsToInt64()}
}

// AsUint32x8 is the method of the vectors for amd64.
func (x Uint64x4) AsUint32x8() Uint32x8 {
	return Uint32x8{x.lo.ReshapeToUint32s(), x.hi.ReshapeToUint32s()}
}

// AsUint8x32 is the method of the vectors for amd64.
func (x Uint64x4) AsUint8x32() Uint8x32 {
	return Uint8x32{x.lo.ReshapeToUint8s(), x.hi.ReshapeToUint8s()}
}

// BitsToInt64 is the method of the vectors for amd64.
func (x Uint64x4) BitsToInt64() Int64x4 {
	return Int64x4{x.lo.BitsToInt64(), x.hi.BitsToInt64()}
}

// GetHi returns the upper half.
func (x Uint64x4) GetHi() Uint64x2 {
	return Uint64x2{x.hi}
}

// GetLo returns the lower half.
func (x Uint64x4) GetLo() Uint64x2 {
	return Uint64x2{x.lo}
}

// Masked is the method of the vectors for amd64.
func (x Uint64x4) Masked(mask Mask64x4) Uint64x4 {
	return Uint64x4{x.lo.Masked(mask.lo), x.hi.Masked(mask.hi)}
}

// Or is the method of the vectors for amd64.
func (x Uint64x4) Or(y Uint64x4) Uint64x4 {
	return Uint64x4{x.lo.Or(y.lo), x.hi.Or(y.hi)}
}

// ReshapeToUint16s is the method of the vectors for amd64.
func (x Uint64x4) ReshapeToUint16s() Uint16x16 {
	return Uint16x16{x.lo.ReshapeToUint16s(), x.hi.ReshapeToUint16s()}
}

// ReshapeToUint32s is the method of the vectors for amd64.
func (x Uint64x4) ReshapeToUint32s() Uint32x8 {
	return Uint32x8{x.lo.ReshapeToUint32s(), x.hi.ReshapeToUint32s()}
}

// ReshapeToUint8s is the method of the vectors for amd64.
func (x Uint64x4) ReshapeToUint8s() Uint8x32 {
	return Uint8x32{x.lo.ReshapeToUint8s(), x.hi.ReshapeToUint8s()}
}

// SetHi replaces the upper half.
func (x Uint64x4) SetHi(y Uint64x2) Uint64x4 {
	return Uint64x4{x.lo, y.v}
}

// SetLo replaces the lower half.
func (x Uint64x4) SetLo(y Uint64x2) Uint64x4 {
	return Uint64x4{y.v, x.hi}
}

// ShiftAllLeft is the method of the vectors for amd64.
func (x Uint64x4) ShiftAllLeft(shift uint64) Uint64x4 {
	return Uint64x4{x.lo.ShiftAllLeft(shift), x.hi.ShiftAllLeft(shift)}
}

// ShiftAllRight is the method of the vectors for amd64.
func (x Uint64x4) ShiftAllRight(shift uint64) Uint64x4 {
	return Uint64x4{x.lo.ShiftAllRight(shift), x.hi.ShiftAllRight(shift)}
}

// ShiftRight shifts each element to the right by the number of bits in the same element of shift. The largest number is 127.
func (x Uint64x4) ShiftRight(shift Uint64x4) Uint64x4 {
	return Uint64x4{shiftRightUint64x2(x.lo, shift.lo), shiftRightUint64x2(x.hi, shift.hi)}
}

// Store is the method of the vectors for amd64.
func (x Uint64x4) Store(s []uint64) {
	s = s[:4]
	x.lo.Store(s)
	x.hi.Store(s[2:])
}

// StoreArray is the method of the vectors for amd64.
func (x Uint64x4) StoreArray(y *[4]uint64) {
	x.lo.Store(y[:])
	x.hi.Store(y[2:])
}

// Sub is the method of the vectors for amd64.
func (x Uint64x4) Sub(y Uint64x4) Uint64x4 {
	return Uint64x4{x.lo.Sub(y.lo), x.hi.Sub(y.hi)}
}
