# SPDX-License-Identifier: Apache-2.0
$ErrorActionPreference = 'Stop'
$release = 'https://github.com/deluxesande/shoal/releases/download/v1.1.0'

if ($env:OS -ne 'Windows_NT') {
    throw 'Shoal installer: expected Windows.'
}
$architecture = $env:PROCESSOR_ARCHITEW6432
if (-not $architecture) {
    $architecture = $env:PROCESSOR_ARCHITECTURE
}
switch ($architecture) {
    'AMD64' { $asset = 'anomalyd-windows-amd64.exe' }
    'ARM64' { $asset = 'anomalyd-windows-arm64.exe' }
    default { throw 'Shoal installer: expected x86-64 or ARM64.' }
}

if (Test-Path -LiteralPath '.\anomalyd.exe') {
    throw 'Shoal installer: .\anomalyd.exe already exists. Move it before installing.'
}

# Download and verify before placing the executable.
$work = New-Item -ItemType Directory -Path ".shoal-install-$([guid]::NewGuid())"
try {
    $binary = Join-Path $work.FullName $asset
    $checksums = Join-Path $work.FullName 'SHA256SUMS'
    Invoke-WebRequest -UseBasicParsing -Uri "$release/$asset" -OutFile $binary
    Invoke-WebRequest -UseBasicParsing -Uri "$release/SHA256SUMS" -OutFile $checksums

    $pattern = '^[0-9a-f]{64}\s+' + [regex]::Escape($asset) + '$'
    $entries = @(Get-Content -LiteralPath $checksums | Where-Object { $_ -match $pattern })
    $actual = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash
    if ($entries.Count -ne 1 -or $actual -ine ($entries[0] -split '\s+')[0]) {
        throw "Shoal installer: SHA-256 verification failed for $asset."
    }

    Move-Item -LiteralPath $binary -Destination '.\anomalyd.exe'
    Write-Output 'Installed .\anomalyd.exe'
} finally {
    Remove-Item -LiteralPath $work.FullName -Recurse -Force
}
