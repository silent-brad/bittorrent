package bitfield

import "fmt"

type Bitfield []byte

func (b Bitfield) HasPiece(pieceIndex int) bool {
	byteIndex := pieceIndex / 8
	offset := pieceIndex % 8
	if byteIndex < 0 || len(b)-1 < byteIndex {
		return false
	}
	return b[byteIndex]>>(7-offset)&1 != 0
}

func (b Bitfield) SetPiece(pieceIndex int) {
	fmt.Printf("piece index is %d\n", pieceIndex)
	byteIndex := pieceIndex / 8
	fmt.Printf("byte index is %d\n", byteIndex)
	offset := pieceIndex % 8
	fmt.Printf("offset is %d\n", offset)
	if byteIndex < 0 || len(b)-1 < byteIndex {
		return
	}
	b[byteIndex] |= 1 << (7 - offset)
}
