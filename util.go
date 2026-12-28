package buffstreams

import (
	"encoding/binary"
	"math"
)

func byteArrayToUInt32(bytes []byte) (result int64, bytesRead int) {
	return binary.Varint(bytes)
}

func intToByteArray(value int64, bufferSize int) []byte {
	toWriteLen := make([]byte, bufferSize)
	binary.PutVarint(toWriteLen, value)
	return toWriteLen
}

// Keep the existing fixed header width for wire compatibility, but never
// allocate less than the signed varint encoding of the maximum message size.
func messageSizeToBitLength(messageSize int) int {
	bytes := float64(messageSize)
	header := int(math.Ceil(math.Floor(math.Log2(bytes)+1)/8.0)) + 1
	var buf [binary.MaxVarintLen64]byte
	if n := binary.PutVarint(buf[:], int64(messageSize)); n > header {
		return n
	}
	return header
}
