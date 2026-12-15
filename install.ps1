# Install Huawei Cloud CLI (Windows).
# Release tags use the vA.B.C format.
# Asset names use huaweicloud-cli-<version>-windows-amd64.zip; <version> is the tag without its leading v.
# Usage: irm <url>/install.ps1 | iex
# No parameters. Installs to %LOCALAPPDATA%\hcloud by default; override with HCLOUD_INSTALL_DIR.
# Runs in an isolated scope so iex does not alter the caller error handling and functions.
& {
param([Parameter(ValueFromRemainingArguments = $true)][object[]]$Rest)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$GitHubOwner = 'huaweicloud'
$GitHubRepo = 'huaweicloud-cli'
$BinName = 'hcloud.exe'
$TagPattern = '^v[0-9]+\.[0-9]+\.[0-9]+$'
$DownloadTimeoutMs = 900000
$ConnectTimeoutMs = 30000
$MaxAttempts = 3

function Say([string]$Message) {
    Write-Host "==> $Message"
}

function Abort {
    param([Parameter(Mandatory = $true)][string[]]$Message)
    Write-Host "Error: $($Message[0])" -ForegroundColor Red
    if ($Message.Length -gt 1) {
        foreach ($line in $Message[1..($Message.Length - 1)]) {
            Write-Host $line -ForegroundColor Red
        }
    }
    throw $Message[0]
}

function Enable-Tls12 {
    try {
        $protocols = [Net.SecurityProtocolType]::Tls12
        if ([enum]::GetNames([Net.SecurityProtocolType]) -contains 'Tls13') {
            $protocols = $protocols -bor [Net.SecurityProtocolType]::Tls13
        }
        [Net.ServicePointManager]::SecurityProtocol = $protocols
    } catch {
        # TLS 1.2 is enabled by default on modern .NET.
    }
}

function New-Request([string]$Url) {
    $request = [System.Net.HttpWebRequest][System.Net.WebRequest]::Create($Url)
    $request.UserAgent = $GitHubRepo
    $request.AllowAutoRedirect = $true
    $request.MaximumAutomaticRedirections = 10
    $request.Timeout = $ConnectTimeoutMs
    $request.ReadWriteTimeout = $DownloadTimeoutMs
    return $request
}

function Get-WebExceptionText($ErrorRecord) {
    $message = $ErrorRecord.Exception.Message
    if ($ErrorRecord.Exception.InnerException) {
        $message = "$message $($ErrorRecord.Exception.InnerException.Message)"
    }
    return $message.Trim()
}

function Resolve-LatestTag {
    $url = "https://github.com/$GitHubOwner/$GitHubRepo/releases/latest"
    $effective = $null
    try {
        $request = New-Request $url
        $response = $request.GetResponse()
        try {
            $effective = $response.ResponseUri.AbsoluteUri
        } finally {
            $response.Close()
        }
    } catch {
        Abort @('failed to query the latest release.', (Get-WebExceptionText $_))
    }

    $effective = $effective -replace '[\?#].*$', ''
    $effective = $effective.TrimEnd('/')
    $prefix = "https://github.com/$GitHubOwner/$GitHubRepo/releases/tag/"
    if (-not $effective.StartsWith($prefix)) {
        Abort @('failed to query the latest release.', "unexpected redirect: $effective")
    }
    $tag = $effective.Substring($prefix.Length)
    if ($tag.Contains('/') -or $tag -notmatch $TagPattern) {
        Abort @("invalid latest release tag: $tag.", 'A tag must look like vA.B.C (e.g. v1.0.0).')
    }
    return $tag
}

function Save-Url([string]$Url, [string]$Destination) {
    $name = Split-Path -Leaf $Url
    Say "Downloading $Url"
    $lastError = $null
    for ($attempt = 1; $attempt -le $MaxAttempts; $attempt++) {
        if (Test-Path -LiteralPath $Destination) {
            Remove-Item -LiteralPath $Destination -Force
        }
        try {
            $request = New-Request $Url
            $response = $request.GetResponse()
            try {
                $inputStream = $response.GetResponseStream()
                $outputStream = [System.IO.File]::Create($Destination)
                try {
                    $inputStream.CopyTo($outputStream)
                } finally {
                    $outputStream.Close()
                    $inputStream.Close()
                }
            } finally {
                $response.Close()
            }
            $item = Get-Item -LiteralPath $Destination
            if ($item.Length -le 0) {
                throw "downloaded file is empty: $name."
            }
            return
        } catch {
            $lastError = $_
            if (Test-Path -LiteralPath $Destination) {
                Remove-Item -LiteralPath $Destination -Force -ErrorAction SilentlyContinue
            }
            if ($attempt -lt $MaxAttempts) {
                Start-Sleep -Seconds 1
            }
        }
    }
    $detail = Get-WebExceptionText $lastError
    if ($detail) {
        Abort @("failed to download $name.", $detail)
    }
    Abort @("failed to download $name.")
}

function Get-ExpectedSha256([string]$ChecksumPath, [string]$Name) {
    foreach ($raw in [System.IO.File]::ReadAllLines($ChecksumPath)) {
        $line = $raw.Trim().TrimStart([char]0xFEFF)
        if (-not $line -or $line.StartsWith('#')) {
            continue
        }
        $parts = $line -split '\s+', 2
        $hash = $parts[0].ToLowerInvariant()
        $file = ''
        if ($parts.Length -gt 1) {
            $file = $parts[1]
            if ($file.StartsWith('*')) {
                $file = $file.Substring(1)
            }
            $file = $file.Trim()
        }
        if ($hash -match '^[0-9a-f]{64}$' -and $file -eq $Name) {
            return $hash
        }
    }
    return $null
}

function Assert-Checksum([string]$ArchivePath, [string]$ChecksumPath, [string]$Name) {
    $expected = Get-ExpectedSha256 $ChecksumPath $Name
    if (-not $expected) {
        Abort @("$Name.sha256 does not contain a SHA256 for $Name.")
    }
    $actual = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) {
        Abort @("SHA256 mismatch for $Name.", "expected: $expected", "actual:   $actual")
    }
}

function Test-SafeZipEntry([string]$Name) {
    $normalized = $Name.Replace('\', '/')
    if ($normalized.StartsWith('/') -or $normalized -match '^[A-Za-z]:') {
        return $false
    }
    foreach ($part in $normalized.Split('/')) {
        if ($part -eq '..') {
            return $false
        }
    }
    return $true
}

function Expand-Binary([string]$ArchivePath, [string]$Destination) {
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::OpenRead($ArchivePath)
    try {
        $binary = $null
        foreach ($entry in $zip.Entries) {
            if (-not (Test-SafeZipEntry $entry.FullName)) {
                Abort @("archive contains an unsafe path: $($entry.FullName).")
            }
            $normalized = $entry.FullName.Replace('\', '/')
            if ($normalized -eq $BinName) {
                $binary = $entry
            }
        }
        if (-not $binary -or $binary.Length -le 0) {
            Abort @("archive has no top-level $BinName executable.")
        }
        $output = [System.IO.File]::Create($Destination)
        try {
            $inputStream = $binary.Open()
            try {
                $inputStream.CopyTo($output)
            } finally {
                $inputStream.Close()
            }
        } finally {
            $output.Close()
        }
    } finally {
        $zip.Dispose()
    }
    $extracted = Get-Item -LiteralPath $Destination
    if ($extracted.PSIsContainer -or $extracted.Length -le 0) {
        Abort @("archive has no top-level $BinName executable.")
    }
}

function Assert-WritableInstallDir([string]$Directory) {
    if ([string]::IsNullOrWhiteSpace($Directory)) {
        Abort @('HCLOUD_INSTALL_DIR must be a directory.')
    }
    $trimmed = $Directory.TrimEnd('\', '/')
    $root = [System.IO.Path]::GetPathRoot($trimmed)
    if ($trimmed -eq $root.TrimEnd('\', '/')) {
        Abort @('HCLOUD_INSTALL_DIR must be a directory other than the drive root.')
    }
    if (Test-Path -LiteralPath $trimmed) {
        if (-not (Test-Path -LiteralPath $trimmed -PathType Container)) {
            Abort @("$trimmed exists and is not a directory.")
        }
    }
    try {
        New-Item -ItemType Directory -Force -Path $trimmed | Out-Null
        $probe = Join-Path $trimmed ".hcloud.write-test.$PID"
        New-Item -ItemType File -Path $probe -Force | Out-Null
        Remove-Item -LiteralPath $probe -Force
    } catch {
        Abort @(
            "cannot write to $trimmed.",
            'Set HCLOUD_INSTALL_DIR to a directory the current user can write.',
            (Get-WebExceptionText $_)
        )
    }
    return $trimmed
}

function Install-Binary([string]$Source, [string]$Directory) {
    $destination = Join-Path $Directory $BinName
    $staged = Join-Path $Directory ".hcloud.install-tmp.$PID"
    if (Test-Path -LiteralPath $destination) {
        $existing = Get-Item -LiteralPath $destination -Force
        if ($existing.PSIsContainer) {
            Abort @("$destination exists and is a directory.")
        }
    }

    Say "Installing $BinName to $destination"
    if (Test-Path -LiteralPath $destination) {
        Say "Replacing the existing $BinName executable"
    }

    $backup = Join-Path $Directory (".hcloud.install-bak.$PID." + [guid]::NewGuid().ToString('N'))
    try {
        [System.IO.File]::Copy($Source, $staged, $true)
        if (Test-Path -LiteralPath $destination) {
            $existing = Get-Item -LiteralPath $destination -Force
            if ($existing.Attributes -band [System.IO.FileAttributes]::ReparsePoint) {
                # Exclude the symlink itself so Replace/Move does not write to the link target.
                [System.IO.File]::Delete($destination)
                [System.IO.File]::Move($staged, $destination)
            } else {
                # Replace swaps in the new file atomically within the same directory; the old file remains until it succeeds.
                [System.IO.File]::Replace($staged, $destination, $backup, $true)
                Remove-Item -LiteralPath $backup -Force -ErrorAction SilentlyContinue
            }
        } else {
            [System.IO.File]::Move($staged, $destination)
        }
    } catch {
        Abort @("failed to install $destination.", (Get-WebExceptionText $_))
    } finally {
        if (Test-Path -LiteralPath $staged) {
            Remove-Item -LiteralPath $staged -Force -ErrorAction SilentlyContinue
        }
    }
}

function Get-NormalizedPath([string]$Entry) {
    if ([string]::IsNullOrWhiteSpace($Entry)) {
        return ''
    }
    $expanded = [Environment]::ExpandEnvironmentVariables($Entry.Trim())
    return $expanded.TrimEnd('\', '/').ToLowerInvariant()
}

function Test-PathEntryPresent([string]$PathValue, [string]$Directory) {
    if ([string]::IsNullOrEmpty($PathValue)) {
        return $false
    }
    $target = Get-NormalizedPath $Directory
    foreach ($entry in ($PathValue -split ';')) {
        if ((Get-NormalizedPath $entry) -eq $target) {
            return $true
        }
    }
    return $false
}

function Get-PathRegistryKey([EnvironmentVariableTarget]$Target, [bool]$Writable) {
    if ($Target -eq [EnvironmentVariableTarget]::Machine) {
        return [Microsoft.Win32.Registry]::LocalMachine.OpenSubKey(
            'SYSTEM\CurrentControlSet\Control\Session Manager\Environment',
            $Writable
        )
    }
    if ($Writable) {
        return [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
    }
    return [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $false)
}

function Get-RawPath([EnvironmentVariableTarget]$Target) {
    $key = Get-PathRegistryKey $Target $false
    if (-not $key) {
        return ''
    }
    try {
        $value = $key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        if ($null -eq $value) {
            return ''
        }
        return [string]$value
    } finally {
        $key.Close()
    }
}

function Set-RawPath([EnvironmentVariableTarget]$Target, [string]$Value) {
    $key = Get-PathRegistryKey $Target $true
    if (-not $key) {
        throw "unable to open the $Target PATH registry key."
    }
    try {
        $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
        try {
            $kind = $key.GetValueKind('Path')
        } catch {
            # Create PATH as an expandable string when absent, preserving entries like %SystemRoot%.
        }
        $key.SetValue('Path', $Value, $kind)
    } finally {
        $key.Close()
    }
}

function Get-PathScope([string]$Directory) {
    $full = [System.IO.Path]::GetFullPath($Directory)
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = New-Object Security.Principal.WindowsPrincipal($identity)
    $isAdmin = $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
    if (-not $isAdmin) {
        return [EnvironmentVariableTarget]::User
    }
    $roots = @($env:ProgramFiles, ${env:ProgramFiles(x86)}, $env:SystemRoot) | Where-Object { $_ }
    foreach ($root in $roots) {
        $prefix = $root.TrimEnd('\', '/')
        if ($full.StartsWith($prefix + '\', [System.StringComparison]::OrdinalIgnoreCase)) {
            return [EnvironmentVariableTarget]::Machine
        }
    }
    return [EnvironmentVariableTarget]::User
}

function Publish-EnvironmentChange {
    if (-not ('Native.PathNotify' -as [type])) {
        Add-Type -Namespace Native -Name PathNotify -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("user32.dll", SetLastError = true, CharSet = System.Runtime.InteropServices.CharSet.Auto)]
public static extern System.IntPtr SendMessageTimeout(
    System.IntPtr hWnd,
    uint Msg,
    System.UIntPtr wParam,
    string lParam,
    uint fuFlags,
    uint uTimeout,
    out System.UIntPtr lpdwResult);
'@
    }
    $result = [UIntPtr]::Zero
    [void][Native.PathNotify]::SendMessageTimeout(
        [IntPtr]0xffff,
        0x001A,
        [UIntPtr]::Zero,
        'Environment',
        2,
        5000,
        [ref]$result
    )
}

function Add-InstallDirToPath([string]$Directory) {
    if (Test-PathEntryPresent $env:Path $Directory) {
        return
    }
    $userPath = Get-RawPath ([EnvironmentVariableTarget]::User)
    $machinePath = Get-RawPath ([EnvironmentVariableTarget]::Machine)
    $persisted = (Test-PathEntryPresent $userPath $Directory) -or (Test-PathEntryPresent $machinePath $Directory)
    if (-not $persisted) {
        $target = Get-PathScope $Directory
        $existing = if ($target -eq [EnvironmentVariableTarget]::Machine) { $machinePath } else { $userPath }
        $updated = $Directory
        if (-not [string]::IsNullOrWhiteSpace($existing)) {
            $updated = $existing.TrimEnd(';') + ';' + $Directory
        }
        try {
            Set-RawPath $target $updated
        } catch {
            if ($target -ne [EnvironmentVariableTarget]::User) {
                $target = [EnvironmentVariableTarget]::User
                $existing = $userPath
                $updated = $Directory
                if (-not [string]::IsNullOrWhiteSpace($existing)) {
                    $updated = $existing.TrimEnd(';') + ';' + $Directory
                }
                Set-RawPath $target $updated
            } else {
                throw
            }
        }
        try {
            Publish-EnvironmentChange
        } catch {
            # The current session is still updated; new windows may need to reopen to see PATH.
        }
        Say "Added $Directory to the $target PATH."
    } else {
        Say "Added $Directory to the current session PATH."
    }
    if ([string]::IsNullOrEmpty($env:Path)) {
        $env:Path = $Directory
    } elseif ($env:Path.EndsWith(';')) {
        $env:Path += $Directory
    } else {
        $env:Path += ';' + $Directory
    }
}

if (@($Rest).Count -gt 0) {
    Abort @('this script installs the latest release and accepts no arguments.')
}

if ($env:OS -ne 'Windows_NT') {
    Abort @('this script supports Windows only.')
}

$arch = $env:PROCESSOR_ARCHITEW6432
if (-not $arch) {
    $arch = $env:PROCESSOR_ARCHITECTURE
}
if ($arch -ne 'AMD64') {
    Abort @("only windows/amd64 is published, found: $arch.")
}

$installDir = $env:HCLOUD_INSTALL_DIR
if (-not $installDir) {
    $localAppData = $env:LOCALAPPDATA
    if (-not $localAppData) {
        $localAppData = [Environment]::GetFolderPath('LocalApplicationData')
    }
    if (-not $localAppData) {
        Abort @('LOCALAPPDATA is not set. Set HCLOUD_INSTALL_DIR to the install directory.')
    }
    $installDir = Join-Path $localAppData 'hcloud'
}
$installDir = Assert-WritableInstallDir $installDir

$previousProtocol = [Net.ServicePointManager]::SecurityProtocol
try {
    Enable-Tls12
    $workDir = Join-Path ([System.IO.Path]::GetTempPath()) ("hcloud." + [System.IO.Path]::GetRandomFileName())
    New-Item -ItemType Directory -Path $workDir | Out-Null

try {
    Say 'Resolving latest release'
    $tagName = Resolve-LatestTag
    $version = $tagName.Substring(1)
    $archive = "huaweicloud-cli-$version-windows-amd64.zip"
    $releaseRoot = "https://github.com/$GitHubOwner/$GitHubRepo/releases/download/$tagName"
    Say "Installing Huawei Cloud CLI $version (windows/amd64)"

    $archivePath = Join-Path $workDir $archive
    $checksumPath = "$archivePath.sha256"
    Save-Url "$releaseRoot/$archive" $archivePath
    Save-Url "$releaseRoot/$archive.sha256" $checksumPath

    Say 'Verifying checksum'
    Assert-Checksum $archivePath $checksumPath $archive

    Say "Extracting $archive"
    $binaryPath = Join-Path $workDir $BinName
    Expand-Binary $archivePath $binaryPath
    Install-Binary $binaryPath $installDir

    $installed = Join-Path $installDir $BinName
    Say "Successfully installed Huawei Cloud CLI $version to $installed"
    try {
        Add-InstallDirToPath $installDir
    } catch {
        Say "Installed, but failed to update PATH. Add $installDir to PATH manually."
        Say (Get-WebExceptionText $_)
    }
} finally {
    if ($workDir -and (Test-Path -LiteralPath $workDir)) {
        Remove-Item -LiteralPath $workDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
} finally {
    [Net.ServicePointManager]::SecurityProtocol = $previousProtocol
}
} @args