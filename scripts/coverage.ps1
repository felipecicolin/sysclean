. "$PSScriptRoot\common.ps1"
Initialize-GoToolchain

& go test -race ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

& go test '-covermode=atomic' '-coverprofile=coverage.out' ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$coverage = & go tool cover '-func=coverage.out'
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$coverage | Write-Output
$total = ($coverage | Select-String "total:\s+\(statements\)\s+(\d+\.\d+)%" | ForEach-Object { $_.Matches[0].Groups[1].Value })
if ($total -ne "100.0") {
    throw "coverage gate failed: expected 100.0%, got $total%"
}
