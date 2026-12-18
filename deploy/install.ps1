$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$Repository = 'irfnmzk/miko'
$Asset = 'miko-desktop-windows-amd64.exe'
$InstallFolder = Join-Path $env:LOCALAPPDATA 'Programs\miko'
$InstalledExe = Join-Path $InstallFolder 'miko.exe'
$ShortcutPath = Join-Path ([Environment]::GetFolderPath('Programs')) 'miko.lnk'

function Get-ReleaseVersion {
    if ($env:MIKO_VERSION) {
        return $env:MIKO_VERSION
    }
    $latest = Invoke-RestMethod -UseBasicParsing -Uri "https://api.github.com/repos/$Repository/releases/latest" -Headers @{ 'User-Agent' = 'miko-installer' }
    return $latest.tag_name
}

function Get-ExpectedHash([string]$ChecksumsPath, [string]$Name) {
    foreach ($line in Get-Content -LiteralPath $ChecksumsPath) {
        $parts = $line -split '\s+', 2
        if ($parts.Count -eq 2 -and $parts[1].TrimStart('*') -eq $Name) {
            return $parts[0].ToLowerInvariant()
        }
    }
    throw "$Name is not in the release checksums"
}

function Save-VerifiedDesktop([string]$Version, [string]$Folder) {
    $base = "https://github.com/$Repository/releases/download/$Version"
    $downloaded = Join-Path $Folder $Asset
    $checksums = Join-Path $Folder 'checksums.txt'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/$Asset" -OutFile $downloaded
    Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -OutFile $checksums
    $expected = Get-ExpectedHash $checksums $Asset
    $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $downloaded).Hash.ToLowerInvariant()
    if ($expected -ne $actual) {
        throw "The checksum of $Asset does not match; nothing was installed"
    }
    return $downloaded
}

function Install-Desktop([string]$Downloaded) {
    New-Item -ItemType Directory -Force -Path $InstallFolder | Out-Null
    $staged = "$InstalledExe.new"
    Copy-Item -LiteralPath $Downloaded -Destination $staged -Force
    if (Test-Path -LiteralPath $InstalledExe) {
        $previous = "$InstalledExe.old"
        Remove-Item -LiteralPath $previous -Force -ErrorAction SilentlyContinue
        Move-Item -LiteralPath $InstalledExe -Destination $previous -Force
    }
    Move-Item -LiteralPath $staged -Destination $InstalledExe -Force
}

function New-StartMenuShortcut {
    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut($ShortcutPath)
    $shortcut.TargetPath = $InstalledExe
    $shortcut.WorkingDirectory = $InstallFolder
    $shortcut.Description = 'AI teammates on your own machine'
    $shortcut.Save()
}

function Install-Miko {
    $version = Get-ReleaseVersion
    if (-not $version) {
        throw "No miko release found on https://github.com/$Repository/releases"
    }
    Write-Host "Installing miko $version into $InstallFolder"
    $folder = Join-Path ([IO.Path]::GetTempPath()) ("miko-install-" + [Guid]::NewGuid())
    New-Item -ItemType Directory -Path $folder | Out-Null
    try {
        $downloaded = Save-VerifiedDesktop $version $folder
        Install-Desktop $downloaded
    }
    finally {
        Remove-Item -LiteralPath $folder -Recurse -Force -ErrorAction SilentlyContinue
    }
    New-StartMenuShortcut
    Write-Host ''
    Write-Host 'miko is installed. Open it from the Start menu.'
    Write-Host 'If miko was open, quit it and open it again to use the new version.'
}

Install-Miko
