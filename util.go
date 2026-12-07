package stratum

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
)

// common util funcs

const hexDigits = "0123456789abcdef"

// encodeBigEndian encodes a uint32 as a big-endian hex string.
func encodeBigEndian(n uint32) string {
	b := [8]byte{
		hexDigits[n>>28],
		hexDigits[n>>24&0xf],
		hexDigits[n>>20&0xf],
		hexDigits[n>>16&0xf],
		hexDigits[n>>12&0xf],
		hexDigits[n>>8&0xf],
		hexDigits[n>>4&0xf],
		hexDigits[n&0xf],
	}
	return string(b[:])
}

// decodeBigEndian decodes a big-endian hex string into a uint32.
func decodeBigEndian(s string) (uint32, error) {
	b, err := decodeUint32Bytes(s)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b[:]), nil
}

// encodeLittleEndian encodes a uint32 as a little-endian hex string.
func encodeLittleEndian(n uint32) string {
	b := [8]byte{
		hexDigits[n>>4&0xf],
		hexDigits[n&0xf],
		hexDigits[n>>12&0xf],
		hexDigits[n>>8&0xf],
		hexDigits[n>>20&0xf],
		hexDigits[n>>16&0xf],
		hexDigits[n>>28&0xf],
		hexDigits[n>>24&0xf],
	}
	return string(b[:])
}

// decodeLittleEndian decodes a little-endian hex string into a uint32.
func decodeLittleEndian(s string) (uint32, error) {
	b, err := decodeUint32Bytes(s)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(b[:]), nil
}

// decodeUint32Bytes decodes exactly four bytes from a hex string.
func decodeUint32Bytes(s string) ([4]byte, error) {
	var b [4]byte
	if len(s) != 8 {
		return b, errors.New("invalid length")
	}
	if _, err := hex.Decode(b[:], []byte(s)); err != nil {
		return b, err
	}
	return b, nil
}

// Internal helper to assert difficulty as a positive, non-zero float64
func validDifficulty(u any) bool {
	switch d := u.(type) {
	case float64:
		return d > 0
	default:
		return false
	}
}

// swapWordEndianness swaps the endianness of each 4-byte word in the buffer.
// Ported from public-pool.
func swapWordEndianness(buf []byte) []byte {
	swapped := make([]byte, len(buf))

	completeWords := len(buf) / 4 * 4
	for i := 0; i < completeWords; i += 4 {
		swapped[i] = buf[i+3]
		swapped[i+1] = buf[i+2]
		swapped[i+2] = buf[i+1]
		swapped[i+3] = buf[i]
	}
	copy(swapped[completeWords:], buf[completeWords:])
	return swapped
}
