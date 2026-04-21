. "$PSScriptRoot\common.ps1"
Initialize-GoToolchain

Invoke-Checked "go" @("vet", "./...")
Invoke-Checked "staticcheck" @("./...")
Invoke-Checked "golangci-lint" @("run")
