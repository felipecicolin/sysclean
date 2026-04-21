$ErrorActionPreference = "Stop"

function Add-PathIfExists {
    param([string]$Path)
    if ((Test-Path $Path) -and (($env:Path -split ';') -notcontains $Path)) {
        $env:Path = "$Path;$env:Path"
    }
}

function Initialize-GoToolchain {
    Add-PathIfExists "C:\Program Files\Go\bin"
    Add-PathIfExists (Join-Path $env:USERPROFILE "go\bin")

    if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
        $gcc = Get-ChildItem "$env:LOCALAPPDATA\Microsoft\WinGet\Packages" -Recurse -Filter gcc.exe -ErrorAction SilentlyContinue |
            Where-Object { $_.FullName -like "*WinLibs.POSIX.UCRT*mingw64\bin\gcc.exe" } |
            Select-Object -First 1
        if ($gcc) {
            Add-PathIfExists $gcc.DirectoryName
        }
    }

    $tmp = Join-Path (Get-Location) ".gotmp"
    New-Item -ItemType Directory -Force -Path $tmp | Out-Null
    $env:GOTMPDIR = $tmp
    $env:CGO_ENABLED = "1"
}

function Invoke-Checked {
    param(
        [Parameter(Mandatory = $true)]
        [string]$FilePath,
        [string[]]$Arguments = @()
    )

    & $FilePath @Arguments
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
}
