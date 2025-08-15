<#
Helper script to download FFmpeg static builds for common platforms into the
ffmpeg/ directory. This is a convenience; URLs may need to be updated over time.
#>

param(
    [string]$outDir = "ffmpeg",
    [switch]$windows,
    [switch]$linux
)

# If no platform switches provided, attempt windows and linux by default
if (-not ($windows -or $linux)) {
    $windows = $true
    $linux = $true
}

if (-not (Test-Path $outDir)) { New-Item -ItemType Directory -Path $outDir | Out-Null }

function Download-File($url, $dest) {
    Write-Host "Downloading $url -> $dest"
    Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing
}

if ($windows) {
    $winDir = Join-Path $outDir "windows"
    if (-not (Test-Path $winDir)) { New-Item -ItemType Directory -Path $winDir | Out-Null }
    # Use BtbN FFmpeg Builds release page and pick a matching Windows asset
    # Use GitHub Releases API to find the latest BtbN FFmpeg build
    $apiUrl = 'https://api.github.com/repos/BtbN/FFmpeg-Builds/releases/latest'
    Write-Host "Querying $apiUrl"
    try {
        $rel = Invoke-RestMethod -Uri $apiUrl -UseBasicParsing
    } catch {
        Write-Host "Failed to query GitHub API: $_"
        return
    }

    # Try to find a Windows x64 zip asset by name
    $asset = $rel.assets | Where-Object { $_.name -match 'win64' -and $_.name -match '\.zip$' } | Select-Object -First 1
    if ($null -ne $asset) {
        $assetUrl = $asset.browser_download_url
        $zip = Join-Path $winDir 'ffmpeg.zip'
        Download-File $assetUrl $zip
        Expand-Archive $zip -DestinationPath $winDir -Force
        Remove-Item $zip -Force

        # locate ffmpeg.exe and ffprobe.exe inside the extracted tree and copy to root
        $found = Get-ChildItem -Path $winDir -Recurse -Filter 'ffmpeg.exe' -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($null -ne $found) {
            $dest = (Join-Path $winDir 'ffmpeg.exe')
            try {
                $srcResolved = (Get-Item $found.FullName).FullName
                $dstResolved = $null
                if (Test-Path $dest) { $dstResolved = (Get-Item $dest).FullName }
                if ($srcResolved -ne $dstResolved) { Copy-Item $found.FullName $dest -Force }
            } catch {
                # fallback: attempt copy and ignore self-overwrite
                try { Copy-Item $found.FullName $dest -Force } catch { }
            }
        }
        $found = Get-ChildItem -Path $winDir -Recurse -Filter 'ffprobe.exe' -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($null -ne $found) {
            $dest = (Join-Path $winDir 'ffprobe.exe')
            try {
                $srcResolved = (Get-Item $found.FullName).FullName
                $dstResolved = $null
                if (Test-Path $dest) { $dstResolved = (Get-Item $dest).FullName }
                if ($srcResolved -ne $dstResolved) { Copy-Item $found.FullName $dest -Force }
            } catch {
                try { Copy-Item $found.FullName $dest -Force } catch { }
            }
        }
    } else {
        Write-Host "Could not find a Windows asset in the latest release; please download manually and place binaries under $winDir"
    }
}

if ($linux) {
    $linDir = Join-Path $outDir "linux"
    if (-not (Test-Path $linDir)) { New-Item -ItemType Directory -Path $linDir | Out-Null }
    # Use BtbN release page and pick a linux static asset
    $apiUrl = 'https://api.github.com/repos/BtbN/FFmpeg-Builds/releases/latest'
    Write-Host "Querying $apiUrl"
    try {
        $rel = Invoke-RestMethod -Uri $apiUrl -UseBasicParsing
    } catch {
        Write-Host "Failed to query GitHub API: $_"
        return
    }

    # Try to find a linux asset by name (broader match)
    $asset = $rel.assets | Where-Object { $_.name -match 'linux' -and $_.name -match '(amd64|x86_64|linux64|64|arm64|aarch64)' -and $_.name -match '\.(tar\.xz|tar\.gz|zip|sh|xz)$' } | Select-Object -First 1
    if ($null -ne $asset) {
        $assetUrl = $asset.browser_download_url
        $tar = Join-Path $linDir 'ffmpeg.tar.xz'
        $tmp = Join-Path $linDir (Split-Path $asset.name -Leaf)
        Download-File $assetUrl $tmp
        if ($tmp -match '\.zip$') {
            Expand-Archive $tmp -DestinationPath $linDir -Force
            Remove-Item $tmp -Force
        } elseif ($tmp -match '\.tar\.xz$' -or $tmp -match '\.tar\.gz$' -or $tmp -match '\.xz$') {
            tar -xf $tmp -C $linDir
            Remove-Item $tmp -Force
        } elseif ($tmp -match '\.sh$') {
            # some releases are self-extracting installers; try executing to extract
            Write-Host "Downloaded installer script; attempting to extract to $linDir"
            chmod +x $tmp
            & $tmp -y -o $linDir
        } else {
            Write-Host "Downloaded asset $tmp; please inspect and extract into $linDir"
        }

        # locate ffmpeg and ffprobe in the extracted tree and copy to root
        $found = Get-ChildItem -Path $linDir -Recurse -Filter 'ffmpeg' -ErrorAction SilentlyContinue | Where-Object { -not $_.PSIsContainer } | Select-Object -First 1
        if ($null -ne $found) {
            $dest = (Join-Path $linDir 'ffmpeg')
            try {
                $srcResolved = (Get-Item $found.FullName).FullName
                $dstResolved = $null
                if (Test-Path $dest) { $dstResolved = (Get-Item $dest).FullName }
                if ($srcResolved -ne $dstResolved) { Copy-Item $found.FullName $dest -Force }
            } catch {
                try { Copy-Item $found.FullName $dest -Force } catch { }
            }
        }
        $found = Get-ChildItem -Path $linDir -Recurse -Filter 'ffprobe' -ErrorAction SilentlyContinue | Where-Object { -not $_.PSIsContainer } | Select-Object -First 1
        if ($null -ne $found) {
            $dest = (Join-Path $linDir 'ffprobe')
            try {
                $srcResolved = (Get-Item $found.FullName).FullName
                $dstResolved = $null
                if (Test-Path $dest) { $dstResolved = (Get-Item $dest).FullName }
                if ($srcResolved -ne $dstResolved) { Copy-Item $found.FullName $dest -Force }
            } catch {
                try { Copy-Item $found.FullName $dest -Force } catch { }
            }
        }
    } else {
        Write-Host "Could not find a Linux asset in the latest release; please download manually and place binaries under $linDir"
    }
}

Write-Host "Done. Place or move the ffmpeg/ffprobe binaries into platform subfolders as needed."
