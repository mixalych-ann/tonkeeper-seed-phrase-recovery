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

// ParseArgs turns raw argv (without the program name) into Options.
// Positional tokens are mnemonic words; flags may appear anywhere.
func ParseArgs(args []string) (Options, error) {
	opts := Options{Mode: "repair", MaxResults: 10}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--wordlist" || arg == "-w":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("flag %s requires a file path", arg)
			}
			i++
			opts.Wordlist = args[i]
		case strings.HasPrefix(arg, "--wordlist="):
			opts.Wordlist = strings.TrimPrefix(arg, "--wordlist=")
		case arg == "--mode" || arg == "-m":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("flag %s requires a value", arg)
			}
			i++
			opts.Mode = strings.ToLower(args[i])
		case strings.HasPrefix(arg, "--mode="):
			opts.Mode = strings.ToLower(strings.TrimPrefix(arg, "--mode="))
		case arg == "--missing":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("flag %s requires a count", arg)
			}
			i++
			n, err := parseCount(args[i])
			if err != nil {
				return opts, err
			}
			opts.Missing = n
		case strings.HasPrefix(arg, "--missing="):
			n, err := parseCount(strings.TrimPrefix(arg, "--missing="))
			if err != nil {
				return opts, err
			}
			opts.Missing = n
		case arg == "--max" || arg == "--max-results":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("flag %s requires a number", arg)
			}
			i++
			n, err := parseCount(args[i])
			if err != nil {
				return opts, err
			}
			opts.MaxResults = n
		case arg == "--checksum":
			opts.ShowChecks = true
		case arg == "--help" || arg == "-h":
			opts.Mode = "help"
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			opts.Words = append(opts.Words, strings.ToLower(strings.TrimSpace(arg)))
		}
	}
	switch opts.Mode {
	case "repair", "missing", "validate", "help":
	default:
		return opts, fmt.Errorf("unknown mode %q (want repair, missing, validate or help)", opts.Mode)
	}
	if opts.MaxResults <= 0 {
		opts.MaxResults = 10
	}
	return opts, nil
}

func parseCount(raw string) (int, error) {
	n := 0
	if raw == "" {
		return 0, fmt.Errorf("empty numeric value")
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid number %q", raw)
		}
		n = n*10 + int(r-'0')
		if n > 100000 {
			return 0, fmt.Errorf("number %q is too large", raw)
		}
	}
	return n, nil
}

// LoadWordlist reads a newline-separated BIP39-style wordlist from disk.
// Blank lines and surrounding whitespace are ignored; duplicates are dropped.
func LoadWordlist(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open wordlist: %w", err)
	}
	defer f.Close()

	var words []string
	seen := make(map[string]struct{})
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		w := strings.ToLower(strings.TrimSpace(sc.Text()))
		if w == "" {
			continue
		}
		if _, dup := seen[w]; dup {
			continue
		}
		seen[w] = struct{}{}
		words = append(words, w)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read wordlist: %w", err)
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("wordlist %s contains no words", path)
	}
	return words, nil
}
