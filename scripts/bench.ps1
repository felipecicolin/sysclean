. "$PSScriptRoot\common.ps1"
Initialize-GoToolchain

Invoke-Checked "go" @("test", "-run=^$", "-bench=.", "-benchmem", "./...")
