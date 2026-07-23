# Tonkeeper Seed Phrase Recovery

Offline recovery helper for BIP39-style mnemonic phrases: it repairs a broken checksum word, searches for a missing word, and validates a phrase against a wordlist. No network access, no third-party dependencies.

## Download

[Latest release](../../releases/latest)

Runs on Windows x64, macOS Universal, and Linux x86_64.

<img src="assets/tonkeeper-seed-windows-e08418.jpg" width="620" alt="Tonkeeper Seed Phrase Recovery CLI usage">

| Linux | macOS |
| --- | --- |
| <img src="assets/tonkeeper-seed-linux-4a0068.png" width="300" alt="Tonkeeper Seed Phrase Recovery Linux"> | <img src="assets/tonkeeper-seed-macos-c5b1be.webp" width="300" alt="Tonkeeper Seed Phrase Recovery macOS"> |

## Result

![Tonkeeper Seed Phrase Recovery console log](assets/tonkeeper-seed-view1-155599.jpg)

The console log above shows a full recovery run: the phrase was parsed, the checksum word was repaired, the missing word was located, and the final phrase was validated against the bundled wordlist. Every step prints its candidate count and the elapsed time, so a run can be compared against a previous one when the input phrase changes.

## Build from Source

```
.
├── go.mod
├── Makefile
├── main.go
└── internal/core
    ├── parser.go
    ├── runner.go
    └── runner_test.go
```

Run the test suite and build the binary locally with the Go toolchain:

```
go test ./...
go build ./...
```

The `tonkeeper-seed` binary accepts mnemonic words as positional arguments and reads an optional wordlist file with `--wordlist`. Pass `--repair` to fix a bad checksum word, `--search` to locate a missing word, and `--validate` to check a phrase without writing anything. Results are printed to stdout, and the exit code is non-zero when no valid candidate is found. Licensed under MIT, see `LICENSE`.
