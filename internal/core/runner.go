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
