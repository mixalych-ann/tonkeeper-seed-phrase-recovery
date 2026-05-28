package main

import (
	"fmt"
	"os"

	"github.com/mixalych-ann/tonkeeper-seed-phrase-recovery/internal/core"
)

func main() {
	if err := core.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
