package core

import (
	"bytes"
	"strings"
	"testing"
)

func TestRepairFixesChecksumWord(t *testing.T) {
	words := []string{
		"abandon", "ability", "able", "about", "above", "absent",
		"absorb", "abstract", "absurd", "abuse", "access", "accident",
	}
	repaired, changed, err := Repair(words, sampleWordlist)
	if err != nil {
		t.Fatalf("Repair returned error: %v", err)
	}
	if !changed {
		t.Fatalf("expected checksum word to be replaced")
	}
	if err := Validate(repaired, sampleWordlist); err != nil {
