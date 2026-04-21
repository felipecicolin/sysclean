. "$PSScriptRoot\common.ps1"
Initialize-GoToolchain

Invoke-Checked "powershell" @("-ExecutionPolicy", "Bypass", "-File", "$PSScriptRoot\format.ps1")
Invoke-Checked "powershell" @("-ExecutionPolicy", "Bypass", "-File", "$PSScriptRoot\lint.ps1")
Invoke-Checked "powershell" @("-ExecutionPolicy", "Bypass", "-File", "$PSScriptRoot\security.ps1")
Invoke-Checked "powershell" @("-ExecutionPolicy", "Bypass", "-File", "$PSScriptRoot\test.ps1")
Invoke-Checked "powershell" @("-ExecutionPolicy", "Bypass", "-File", "$PSScriptRoot\bench.ps1")
Invoke-Checked "powershell" @("-ExecutionPolicy", "Bypass", "-File", "$PSScriptRoot\coverage.ps1")
