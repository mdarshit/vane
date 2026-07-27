$ErrorActionPreference = "Stop"

$repo = "mdarshit/vane"
$installDir = if ($env:VANE_INSTALL_DIR) { $env:VANE_INSTALL_DIR } else { Join-Path $HOME ".local\bin" }
$arch = switch ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()) {
    "X64" { "amd64" }
    "Arm64" { "arm64" }
    default { throw "Unsupported architecture: $_" }
}

try {
    $release = Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest"
}
catch {
    throw "No GitHub release found for $repo. Publish a tagged release first, or install from source with: go install github.com/$repo/cmd/vane@latest"
}

$version = $release.tag_name.TrimStart("v")
$archive = "vane_${version}_windows_${arch}.zip"
$base = "https://github.com/$repo/releases/download/v$version"
$temp = Join-Path ([System.IO.Path]::GetTempPath()) ("vane-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $temp | Out-Null

try {
    Write-Host "Installing vane $version for windows/$arch"
    $archivePath = Join-Path $temp $archive
    $checksumsPath = Join-Path $temp "checksums.txt"
    Invoke-WebRequest "$base/$archive" -OutFile $archivePath
    Invoke-WebRequest "$base/checksums.txt" -OutFile $checksumsPath
    $line = Get-Content $checksumsPath | Where-Object { $_ -match "\s+$([regex]::Escape($archive))$" } | Select-Object -First 1
    if (-not $line) { throw "Checksum not found for $archive" }
    $expected = ($line -split "\s+")[0].ToLowerInvariant()
    $actual = (Get-FileHash $archivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) { throw "Checksum verification failed" }

    Expand-Archive $archivePath -DestinationPath $temp -Force
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    Copy-Item (Join-Path $temp "vane.exe") (Join-Path $installDir "vane.exe") -Force

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $parts = @($userPath -split ";" | Where-Object { $_ })
    if ($parts -notcontains $installDir) {
        [Environment]::SetEnvironmentVariable("Path", (($parts + $installDir) -join ";"), "User")
        $env:Path = "$env:Path;$installDir"
    }
    Write-Host "Installed $(Join-Path $installDir 'vane.exe')"
    Write-Host "Open a new terminal, then run: vane"
}
finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
