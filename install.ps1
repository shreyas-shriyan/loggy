# Install loggy - the latest release from GitHub.
#
# Usage (PowerShell):
#   irm https://raw.githubusercontent.com/shreyas-shriyan/loggy/main/install.ps1 | iex
#
# Override the install directory:
#   $env:INSTALL_DIR = "$HOME\bin"; irm https://raw.githubusercontent.com/shreyas-shriyan/loggy/main/install.ps1 | iex

function Install-Loggy {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'

    $Repo = 'shreyas-shriyan/loggy'

    # -- OS / arch detection ---------------------------------------------------
    if ([System.Environment]::OSVersion.Platform -ne [System.PlatformID]::Win32NT) {
        throw "This installer is for Windows only. On macOS/Linux, run: curl -sSfL https://raw.githubusercontent.com/$Repo/main/install.sh | sh"
    }

    if ($PSVersionTable.PSVersion.Major -lt 6) {
        [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    }

    $arch = $null
    try {
        $osArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
        switch ($osArch) {
            'x64'   { $arch = 'amd64' }
            'arm64' { $arch = 'arm64' }
        }
    } catch {
        # Fallback for older .NET Framework where RuntimeInformation is unavailable.
    }

    if (-not $arch) {
        $rawArch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
        if ([string]::IsNullOrWhiteSpace($rawArch)) {
            throw 'Could not determine processor architecture.'
        }
        switch ($rawArch.ToUpperInvariant()) {
            'AMD64' { $arch = 'amd64' }
            'ARM64' { $arch = 'arm64' }
            default { throw "Unsupported architecture: $rawArch" }
        }
    }

    # -- Download to temp dir --------------------------------------------------
    # Resolve the latest release via github.com/releases/latest/download (instead
    # of api.github.com) so shared/NAT IPs do not hit the unauthenticated REST API
    # rate limit.
    $headers = @{ 'User-Agent' = 'loggy-installer' }
    $tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("loggy-install-" + [System.Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null

    try {
        $checksumUrl = "https://github.com/$Repo/releases/latest/download/checksums.txt"
        $checksumPath = Join-Path $tmpDir 'checksums.txt'
        Invoke-WebRequest -UseBasicParsing -Uri $checksumUrl -OutFile $checksumPath -Headers $headers

        # -- Resolve version and expected checksum -----------------------------
        $latest = $null
        $archiveName = $null
        $expectedHash = $null
        $pattern = '^\s*([0-9a-fA-F]{64})\s+\*?(loggy_(.+?)_windows_' + [regex]::Escape($arch) + '\.zip)\s*$'

        foreach ($line in (Get-Content -Path $checksumPath -Encoding UTF8)) {
            if ($line -match $pattern) {
                $expectedHash = $Matches[1].ToLowerInvariant()
                $archiveName = $Matches[2]
                $latest = $Matches[3].Trim()
                break
            }
        }

        if ([string]::IsNullOrWhiteSpace($latest) -or -not $expectedHash -or -not $archiveName) {
            throw "Could not find a windows/$arch release archive in checksums.txt"
        }

        Write-Host "Installing loggy v$latest (windows/$arch)..."

        # -- Download and verify archive ---------------------------------------
        $archiveUrl = "https://github.com/$Repo/releases/download/v$latest/$archiveName"
        $archivePath = Join-Path $tmpDir $archiveName
        $extractDir = Join-Path $tmpDir 'extract'

        Invoke-WebRequest -UseBasicParsing -Uri $archiveUrl -OutFile $archivePath -Headers $headers

        $actualHash = (Get-FileHash -Path $archivePath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actualHash -ne $expectedHash) {
            throw "Checksum mismatch for $archiveName (expected $expectedHash, got $actualHash)"
        }
        Write-Host 'Verified SHA-256 checksum.'

        # -- Extract binary ----------------------------------------------------
        Expand-Archive -Path $archivePath -DestinationPath $extractDir -Force
        $extractedExe = Join-Path $extractDir 'loggy.exe'
        if (-not (Test-Path -Path $extractedExe -PathType Leaf)) {
            throw "loggy.exe was not found in $archiveName"
        }

        # -- Choose install directory ------------------------------------------
        if (-not [string]::IsNullOrWhiteSpace($env:INSTALL_DIR)) {
            $installDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($env:INSTALL_DIR.Trim())
        } else {
            $userProfile = if ($HOME) { $HOME } else { $env:USERPROFILE }
            $installDir = Join-Path $userProfile '.local\bin'
        }

        New-Item -ItemType Directory -Path $installDir -Force | Out-Null
        $destExe = Join-Path $installDir 'loggy.exe'
        Copy-Item -Path $extractedExe -Destination $destExe -Force

        # -- Add to PATH (User & current session) ------------------------------
        function Merge-PathEntry {
            param([string]$CurrentPath, [string]$Dir)

            $target = $Dir.Trim().Trim('"').TrimEnd('\', '/')
            $entries = @()
            if (-not [string]::IsNullOrWhiteSpace($CurrentPath)) {
                $entries = @($CurrentPath -split ';' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
            }

            foreach ($entry in $entries) {
                if ($entry.Trim().Trim('"').TrimEnd('\', '/').Equals($target, [StringComparison]::OrdinalIgnoreCase)) {
                    return @{ Path = $CurrentPath; Added = $false }
                }
            }

            $updated = if ($entries.Count -gt 0) { ($entries + $Dir) -join ';' } else { $Dir }
            return @{ Path = $updated; Added = $true }
        }

        $userPathResult = Merge-PathEntry -CurrentPath ([Environment]::GetEnvironmentVariable('Path', 'User')) -Dir $installDir
        if ($userPathResult.Added) {
            [Environment]::SetEnvironmentVariable('Path', $userPathResult.Path, 'User')
        }

        $sessionPathResult = Merge-PathEntry -CurrentPath $env:Path -Dir $installDir
        if ($sessionPathResult.Added) {
            $env:Path = $sessionPathResult.Path
        }

        Write-Host ''
        Write-Host "loggy v$latest installed to $destExe"
        if ($userPathResult.Added) {
            Write-Host "Added $installDir to your user PATH."
        } else {
            Write-Host "$installDir is already in your user PATH."
        }
        Write-Host "Run 'loggy' to get started."
    } finally {
        if (Test-Path -Path $tmpDir) {
            Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
}

Install-Loggy
