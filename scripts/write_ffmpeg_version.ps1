<#
Write embedded ffmpeg VERSION files for each platform.

Usage:
  # write versions for default platforms (windows, linux)
  .\scripts\write_ffmpeg_version.ps1

  # specify platforms
  .\scripts\write_ffmpeg_version.ps1 -Platforms windows,linux

This script searches common locations under `ffmpeg/<platform>/` for an ffmpeg binary,
runs `ffmpeg -version` to obtain a version string and writes it to
`ffmpeg/<platform>/VERSION` (UTF-8). The program's embed logic will prefer this
file when deciding embedded ffmpeg version.
#>
param(
    [Parameter(ValueFromPipelineByPropertyName=$true)]
    [object]$Platforms = @('windows','linux'),
    [switch]$VerboseMode
)

# Normalize Platforms to string[] (accept CSV string or array)
if ($Platforms -is [string]) {
    $Platforms = $Platforms -split ',' | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne '' }
} elseif ($Platforms -is [object[]]) {
    $Platforms = $Platforms | ForEach-Object { $_.ToString().Trim() } | Where-Object { $_ -ne '' }
}

$root = Join-Path -Path (Get-Location) -ChildPath "ffmpeg"

foreach ($plat in $Platforms) {
    $platDir = Join-Path $root $plat
    if (-not (Test-Path $platDir)) {
        Write-Host "Skipping ${plat}: directory not found: ${platDir}"
        continue
    }

    # Common candidate paths (explicit Join-Path calls)
    $candidates = @(
        (Join-Path -Path $platDir -ChildPath 'ffmpeg'),
        (Join-Path -Path $platDir -ChildPath 'ffmpeg.exe'),
        (Join-Path -Path $platDir -ChildPath 'bin\ffmpeg'),
        (Join-Path -Path $platDir -ChildPath 'bin\ffmpeg.exe')
    )

    # Also search recursively for any `ffmpeg` or `ffmpeg.exe` files under the platform folder
    $glob = Get-ChildItem -Path $platDir -Recurse -File -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^ffmpeg(\.exe)?$' }
    if ($glob) {
        $candidates += $glob | ForEach-Object { $_.FullName }
    }

    $found = $null
    $firstNonEmptyVer = $null
    foreach ($c in $candidates | Select-Object -Unique) {
        if (-not (Test-Path $c)) { continue }
        # Try to run this candidate to get version
        try {
            $out = & $c -version 2>&1
            $firstLine = ''
            if ($out) {
                if ($out -is [System.Array]) {
                    foreach ($line in $out) {
                        $t = $line.Trim()
                        if ($t -ne '') { $firstLine = $t; break }
                    }
                } else {
                    $firstLine = $out.ToString().Trim()
                }
            }

            if ($firstLine) {
                # extract token
                if ($firstLine -match 'ffmpeg version\s+([^\s]+)') { $firstNonEmptyVer = $Matches[1] }
                elseif ($firstLine -match 'ffmpeg version\s+([^\s-]+)') { $firstNonEmptyVer = $Matches[1] }
                else { $firstNonEmptyVer = $firstLine }
                $found = $c
                break
            }
            # if firstLine empty, record first found path as fallback
            if (-not $found) { $found = $c }
        } catch {
            # ignore failures and try next candidate
            if (-not $found) { $found = $c }
        }
    }

    if (-not $found) {
        Write-Host "No ffmpeg binary found for platform ${plat} under ${platDir}"
        continue
    }

    Write-Host "Found ffmpeg for ${plat}: ${found}"

    $verToWrite = ''
    if ($firstNonEmptyVer) {
        $verToWrite = $firstNonEmptyVer
    } else {
        # Fallback: try to find FFMPEG_VERSION in headers under the platform folder
        try {
            $hdrs = Get-ChildItem -Path $platDir -Recurse -Include '*.h' -ErrorAction SilentlyContinue
            foreach ($h in $hdrs) {
                $content = Get-Content -Raw -ErrorAction SilentlyContinue -Path $h.FullName
                if ($content -match '#define\s+FFMPEG_VERSION\s+"([^"]+)"') {
                    $verToWrite = $Matches[1]
                    break
                }
            }
        } catch {
            # ignore
        }
    }

    $outFile = Join-Path -Path $platDir -ChildPath 'VERSION'
    Set-Content -Path $outFile -Value $verToWrite -Encoding UTF8
    Write-Host "Wrote version for ${plat} -> ${outFile} : ${verToWrite}"
}
