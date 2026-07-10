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
