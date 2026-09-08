package core

import (
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
)

// checksumBits maps a mnemonic word count to its BIP39 checksum length.
func checksumBits(wordCount int) (int, bool) {
	switch wordCount {
	case 12:
		return 4, true
	case 15:
		return 5, true
	case 18:
		return 6, true
	case 21:
		return 7, true
	case 24:
		return 8, true
	}
	return 0, false
}

// indicesToBytes packs 11-bit word indices into a byte slice.
func indicesToBytes(indices []int) []byte {
	out := make([]byte, 0, len(indices)*11/8+1)
	var acc uint64
	var bits int
	for _, idx := range indices {
		acc = (acc << 11) | uint64(idx)
		bits += 11
		for bits >= 8 {
			bits -= 8
			out = append(out, byte(acc>>uint(bits)))
		}
	}
	if bits > 0 {
		out = append(out, byte(acc<<uint(8-bits)))
	}
	return out
}

// checksumWord returns the 11-bit word index whose top checksumBits bits
// match the leading bits of the SHA-256 digest of the entropy.
func checksumWord(entropy []byte, wordCount int) (int, error) {
	cbits, ok := checksumBits(wordCount)
	if !ok {
