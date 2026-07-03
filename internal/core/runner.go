package core

import (
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
)

// checksumBits maps a mnemonic word count to its BIP39 checksum length.
