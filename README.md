# sysclean

`sysclean` is a Go learning project and read-only cleanup diagnostic tool for Windows and WSL.

Running `sysclean` opens an interactive terminal dashboard. Scriptable commands are also available:

```powershell
go build -o .\.gotmp\sysclean.exe .\cmd\sysclean
.\.gotmp\sysclean.exe
.\.gotmp\sysclean.exe scan --target windows
.\.gotmp\sysclean.exe scan --target all --json
.\.gotmp\sysclean.exe scan --output report.json
.\.gotmp\sysclean.exe doctor
```

The MVP never deletes, moves, quarantines, or modifies cleanup targets. It only reports findings.

## Learning milestones

- CLI structure with Cobra.
- TUI state management with Bubble Tea, Bubbles, and Lip Gloss.
- Filesystem traversal with explicit error handling.
- Concurrency with goroutines, channels, worker pools, and `context.Context`.
- JSON reporting and deterministic table output.
- Unit tests with fakes, temporary directories, and local coverage gates.

## Test and coverage

```powershell
.\scripts\format.ps1
.\scripts\lint.ps1
.\scripts\security.ps1
.\scripts\test.ps1
.\scripts\bench.ps1
.\scripts\coverage.ps1
.\scripts\quality.ps1
```

`quality.ps1` runs the full local gate in this order: format, lint, security, tests, benchmarks, then coverage.

The coverage gate runs the race detector and requires 100% Go statement coverage for the project packages.

On Windows, the race detector needs CGO and a GCC toolchain. The development environment for this repo was prepared with Go and WinLibs via `winget`; the coverage script also searches the WinLibs install path when `gcc` is not yet visible in the current shell.

## Quality tools

- `gofmt` for formatting.
- `go vet`, `staticcheck`, and `golangci-lint` for linting.
- `govulncheck` and `gosec` for security checks.
- `go test -bench=. -benchmem` for performance baselines.
