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
		t.Fatalf("repaired phrase failed validation: %v", err)
	}
	again, changedAgain, err := Repair(repaired, sampleWordlist)
	if err != nil {
		t.Fatalf("second Repair returned error: %v", err)
	}
	if changedAgain {
		t.Fatalf("repair of an already valid phrase should be a no-op")
	}
	if strings.Join(again, " ") != strings.Join(repaired, " ") {
		t.Fatalf("unstable repair: %v vs %v", again, repaired)
	}
}

func TestFindMissingRecoversOriginalWord(t *testing.T) {
	words := []string{
		"abandon", "ability", "able", "about", "above", "absent",
		"absorb", "abstract", "absurd", "abuse", "access", "accident",
	}
	repaired, _, err := Repair(words, sampleWordlist)
	if err != nil {
		t.Fatalf("Repair returned error: %v", err)
	}
	original := repaired[3]
	repaired[3] = ""
	candidates, err := FindMissing(repaired, 3, sampleWordlist)
	if err != nil {
		t.Fatalf("FindMissing returned error: %v", err)
	}
	found := false
	for _, c := range candidates {
		if c == original {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected %q among candidates %v", original, candidates)
	}
}

func TestParseArgsRejectsUnknownWordAndBadMode(t *testing.T) {
	if _, err := ParseArgs([]string{"--mode", "bogus", "abandon"}); err == nil {
		t.Fatalf("expected error for unknown mode")
	}
	opts, err := ParseArgs([]string{"--mode=missing", "--missing", "2", "--max", "3", "abandon", "ability"})
	if err != nil {
		t.Fatalf("ParseArgs returned error: %v", err)
	}
	if opts.Mode != "missing" || opts.Missing != 2 || opts.MaxResults != 3 || len(opts.Words) != 2 {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestRunValidateReportsInvalidPhrase(t *testing.T) {
	var buf bytes.Buffer
	args := []string{"--mode", "validate", "abandon", "ability", "able", "about", "above", "absent", "absorb", "abstract", "absurd", "abuse", "access", "accident"}
	err := Run(args, &buf)
	if err == nil {
		t.Fatalf("expected checksum mismatch error")
	}
	if !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum error, got %v", err)
	}
}
