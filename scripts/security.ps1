. "$PSScriptRoot\common.ps1"
Initialize-GoToolchain

Invoke-Checked "govulncheck" @("./...")
Invoke-Checked "gosec" @("-quiet", "./...")
