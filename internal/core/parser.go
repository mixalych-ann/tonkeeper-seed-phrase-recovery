package core

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Options describes one recovery request parsed from the command line.
// Positional arguments are the mnemonic words; flags refine the operation.
type Options struct {
	Words      []string
	Wordlist   string
	Mode       string
	Missing    int
	MaxResults int
	ShowChecks bool
}

