. "$PSScriptRoot\common.ps1"
Initialize-GoToolchain

$files = Get-ChildItem -Recurse -Filter *.go -File |
    Where-Object { $_.FullName -notlike "*\.git\*" -and $_.FullName -notlike "*\.gotmp\*" } |
    ForEach-Object { $_.FullName }

if ($files.Count -gt 0) {
    Invoke-Checked "gofmt" (@("-w") + $files)
}
