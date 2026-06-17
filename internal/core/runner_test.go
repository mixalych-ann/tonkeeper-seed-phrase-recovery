package core

import (
	"bytes"
	"strings"
	"testing"
)

func TestRepairFixesChecksumWord(t *testing.T) {
	words := []string{
		"abandon", "ability", "able", "about", "above", "absent",
