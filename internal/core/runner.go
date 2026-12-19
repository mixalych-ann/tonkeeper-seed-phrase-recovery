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
		return 0, fmt.Errorf("unsupported word count %d", wordCount)
	}
	digest := sha256.Sum256(entropy)
	var idx int
	for i := 0; i < cbits; i++ {
		bit := (digest[i/8] >> uint(7-i%8)) & 1
		idx = (idx << 1) | int(bit)
	}
	idx <<= uint(11 - cbits)
	return idx, nil
}

// entropyFromWords rebuilds the entropy bytes of a mnemonic from its first
// (wordCount-1) words, ignoring the trailing checksum word.
func entropyFromWords(words []string, index map[string]int) ([]byte, error) {
	entropyWords := len(words) - 1
	indices := make([]int, 0, entropyWords)
	for _, w := range words[:entropyWords] {
		idx, ok := index[w]
		if !ok {
			return nil, fmt.Errorf("word %q is not in the wordlist", w)
		}
		indices = append(indices, idx)
	}
	packed := indicesToBytes(indices)
	entropyBits := entropyWords * 11
	entropyBytes := entropyBits / 8
	if entropyBytes > len(packed) {
		return nil, fmt.Errorf("not enough entropy bits for %d words", len(words))
	}
	return packed[:entropyBytes], nil
}

// Repair replaces the trailing checksum word with the correct one and
// reports whether the phrase already carried a valid checksum.
func Repair(words []string, wordlist []string) (repaired []string, changed bool, err error) {
	if _, ok := checksumBits(len(words)); !ok {
		return nil, false, fmt.Errorf("unsupported word count %d", len(words))
	}
	index := buildIndex(wordlist)
	entropy, err := entropyFromWords(words, index)
	if err != nil {
		return nil, false, err
	}
	want, err := checksumWord(entropy, len(words))
	if err != nil {
		return nil, false, err
	}
	if want >= len(wordlist) {
		return nil, false, fmt.Errorf("checksum index %d out of range for wordlist of %d words", want, len(wordlist))
	}
	out := make([]string, len(words))
	copy(out, words)
	if out[len(out)-1] != wordlist[want] {
		out[len(out)-1] = wordlist[want]
		changed = true
	}
	return out, changed, nil
}

// Validate reports whether a mnemonic is well formed: supported length,
// every word present in the wordlist, and a matching checksum.
func Validate(words []string, wordlist []string) error {
	if _, ok := checksumBits(len(words)); !ok {
		return fmt.Errorf("unsupported word count %d", len(words))
	}
	index := buildIndex(wordlist)
	for _, w := range words {
		if _, ok := index[w]; !ok {
			return fmt.Errorf("word %q is not in the wordlist", w)
		}
	}
	_, changed, err := Repair(words, wordlist)
	if err != nil {
		return err
	}
	if changed {
		return fmt.Errorf("checksum mismatch on word %d", len(words))
	}
	return nil
}

// FindMissing searches the wordlist for the single word that restores a
// valid checksum at position pos (0-based). It returns every candidate.
func FindMissing(words []string, pos int, wordlist []string) ([]string, error) {
	if _, ok := checksumBits(len(words)); !ok {
		return nil, fmt.Errorf("unsupported word count %d", len(words))
	}
	if pos < 0 || pos >= len(words) {
		return nil, fmt.Errorf("position %d out of range for %d words", pos, len(words))
	}
	index := buildIndex(wordlist)
	for i, w := range words {
		if i == pos {
			continue
		}
		if _, ok := index[w]; !ok {
			return nil, fmt.Errorf("word %q is not in the wordlist", w)
		}
	}
	var found []string
	for _, candidate := range wordlist {
		trial := make([]string, len(words))
		copy(trial, words)
		trial[pos] = candidate
		if err := Validate(trial, wordlist); err == nil {
			found = append(found, candidate)
		}
	}
	return found, nil
}

func buildIndex(wordlist []string) map[string]int {
	index := make(map[string]int, len(wordlist))
	for i, w := range wordlist {
		index[w] = i
	}
	return index
}

const usageText = `tonkeeper-seed - offline BIP39 mnemonic recovery helper

Usage:
  tonkeeper-seed [--wordlist FILE] [--mode repair|missing|validate] [--missing N] [--max N] WORD...

Modes:
  repair    replace the trailing checksum word so the phrase validates
  missing   search the wordlist for the missing word at position N (0-based)
  validate  report whether the phrase is well formed

Flags:
  -w, --wordlist FILE   newline-separated wordlist (default: built-in sample)
  -m, --mode MODE       operation to run (default: repair)
      --missing N       zero-based index of the missing word
      --max N           cap the number of reported candidates (default: 10)
      --checksum        print the expected checksum word
`

// Run dispatches one parsed request and writes a human-readable report.
func Run(args []string, out io.Writer) error {
	opts, err := ParseArgs(args)
	if err != nil {
		return err
	}
	if opts.Mode == "help" {
		fmt.Fprint(out, usageText)
		return nil
	}
	if len(opts.Words) == 0 {
		return fmt.Errorf("no mnemonic words supplied; run with --help for usage")
	}
	wordlist := sampleWordlist
	if opts.Wordlist != "" {
		wordlist, err = LoadWordlist(opts.Wordlist)
		if err != nil {
			return err
		}
	}
	switch opts.Mode {
	case "repair":
		repaired, changed, err := Repair(opts.Words, wordlist)
		if err != nil {
			return err
		}
		if changed {
			fmt.Fprintln(out, "repaired:", strings.Join(repaired, " "))
		} else {
			fmt.Fprintln(out, "valid:", strings.Join(repaired, " "))
		}
		if opts.ShowChecks {
			fmt.Fprintln(out, "checksum word:", repaired[len(repaired)-1])
		}
		return nil
	case "validate":
		if err := Validate(opts.Words, wordlist); err != nil {
			return err
		}
		fmt.Fprintln(out, "valid mnemonic with", len(opts.Words), "words")
		return nil
	case "missing":
		if opts.Missing < 0 || opts.Missing >= len(opts.Words) {
			return fmt.Errorf("--missing %d is outside the phrase (0..%d)", opts.Missing, len(opts.Words)-1)
		}
		candidates, err := FindMissing(opts.Words, opts.Missing, wordlist)
		if err != nil {
			return err
		}
		if len(candidates) == 0 {
			fmt.Fprintln(out, "no candidate restores a valid checksum")
			return nil
		}
		if len(candidates) > opts.MaxResults {
			candidates = candidates[:opts.MaxResults]
		}
		fmt.Fprintln(out, "candidates for position", opts.Missing, ":", strings.Join(candidates, " "))
		return nil
	}
	return fmt.Errorf("unknown mode %q", opts.Mode)
}

// sampleWordlist is a compact 32-word BIP39 prefix used when the caller does
// not supply an external wordlist file. It is intentionally small so the
// binary stays self-contained and offline.
var sampleWordlist = []string{
	"abandon", "ability", "able", "about", "above", "absent", "absorb",
	"abstract", "absurd", "abuse", "access", "accident", "account",
	"accuse", "achieve", "acid", "acoustic", "acquire", "across", "act",
	"action", "actor", "actress", "actual", "adapt", "add", "addict",
	"address", "adjust", "admit", "adult", "advance",
}
