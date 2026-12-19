$ErrorActionPreference = "Stop"
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
} catch {}

function Download-File {
    param([string]$Uri, [string]$OutFile, [switch]$ShowProgress)
    if (Get-Command curl.exe -ErrorAction SilentlyContinue) {
        if ($ShowProgress) {
            & curl.exe -fL --progress-bar --retry 2 $Uri -o $OutFile
        } else {
            & curl.exe -fsSL --retry 2 $Uri -o $OutFile
        }
        if ($LASTEXITCODE -ne 0) {
            throw "Tải thất bại ($LASTEXITCODE): $Uri"
        }
    } else {
        Invoke-WebRequest -UseBasicParsing -Uri $Uri -OutFile $OutFile
    }
}

$Repo = if ($env:AE_REPO) { $env:AE_REPO } else { "kansoft-cloud/aenode" }
$InstallDir = if ($env:AE_INSTALL_DIR) { $env:AE_INSTALL_DIR } else { Join-Path (Get-Location) "aenode" }
$Version = if ($env:AE_VERSION) { $env:AE_VERSION } else { "latest" }
$Force = $env:AE_FORCE -eq "1"
$ResolvedVersion = $Version

$Arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLower()
if ($Arch -ne "x64") {
    throw "Kiến trúc CPU chưa được hỗ trợ trên Windows: $Arch (chỉ hỗ trợ x64/amd64)."
}

$BaseUrl = if ($Version -eq "latest") {
    "https://github.com/$Repo/releases/latest/download"
} else {
    "https://github.com/$Repo/releases/download/$Version"
}

$TmpDir = Join-Path $env:TEMP ("aenode-install-" + [Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir | Out-Null

try {
    $ChecksumsPath = Join-Path $TmpDir "checksums.txt"
    if (Get-Command curl.exe -ErrorAction SilentlyContinue) {
        $EffectiveUrl = & curl.exe -fsSL --retry 2 -w "%{url_effective}" "$BaseUrl/checksums.txt" -o $ChecksumsPath
        if ($LASTEXITCODE -ne 0) {
            throw "Tải thất bại ($LASTEXITCODE): $BaseUrl/checksums.txt"
        }
        if ($Version -eq "latest" -and $EffectiveUrl -match "/releases/download/([^/]+)/checksums\.txt$") {
            $ResolvedVersion = $Matches[1]
        }
    } else {
        $Resp = Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/checksums.txt" -OutFile $ChecksumsPath -PassThru
        if ($Version -eq "latest" -and $Resp.BaseResponse.ResponseUri.AbsoluteUri -match "/releases/download/([^/]+)/checksums\.txt$") {
            $ResolvedVersion = $Matches[1]
        }
    }

    $Checksums = @{}
    foreach ($Line in Get-Content $ChecksumsPath) {
        if ($Line -match "^([0-9a-fA-F]{64})\s+(.+)$") {
            $Checksums[$Matches[2].Trim()] = $Matches[1].ToLower()
        }
    }

    if ($ResolvedVersion -ne "latest") {
        $AssetName = "aenode-$ResolvedVersion-windows-amd64.exe"
    } else {
        $AssetName = $Checksums.Keys | Where-Object { $_ -match "^aenode-.+-windows-amd64\.exe$" } | Select-Object -First 1
        if (-not $AssetName) {
            throw "Không tìm thấy asset phù hợp cho windows/amd64 trong checksums.txt"
        }
    }

    $InstalledExe = Join-Path $InstallDir "aenode.exe"
    $IsUpdate = Test-Path $InstalledExe
    $OldVersion = ""
    if ($IsUpdate) {
        try {
            $VerOut = (& $InstalledExe version 2>$null | Select-Object -First 1)
            if ($LASTEXITCODE -eq 0 -and $VerOut -match "^aenode\s+(\S+)") {
                $OldVersion = $Matches[1]
            }
        } catch {}

        if (-not $Force -and $Checksums[$AssetName]) {
            $CurrentHash = (Get-FileHash -Path $InstalledExe -Algorithm SHA256).Hash.ToLower()
            if ($CurrentHash -eq $Checksums[$AssetName]) {
                Write-Host "==> aenode tại $InstallDir đã ở bản mới nhất ($ResolvedVersion)."
                return
            }
        }
    }

    Write-Host "==> Tải $AssetName ($ResolvedVersion) từ $Repo..."
    Download-File "$BaseUrl/$AssetName" (Join-Path $TmpDir $AssetName) -ShowProgress
    Download-File "$BaseUrl/env.example" (Join-Path $TmpDir "env.example")

    foreach ($File in @($AssetName, "env.example")) {
        $Expected = $Checksums[$File]
        if (-not $Expected) {
            throw "Không tìm thấy checksum cho $File"
        }
        $Actual = (Get-FileHash -Path (Join-Path $TmpDir $File) -Algorithm SHA256).Hash.ToLower()
        if ($Expected -ne $Actual) {
            throw "Checksum không khớp cho $File!"
        }
    }

    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Copy-Item -Force (Join-Path $TmpDir $AssetName) (Join-Path $InstallDir "aenode.exe")
    Copy-Item -Force (Join-Path $TmpDir "env.example") (Join-Path $InstallDir "env.example")

    $EnvPath = Join-Path $InstallDir ".env"
    if (-not (Test-Path $EnvPath)) {
        Copy-Item (Join-Path $InstallDir "env.example") $EnvPath
        Write-Host "==> Đã tạo $EnvPath từ env.example"
    } else {
        Write-Host "==> Giữ nguyên $EnvPath hiện có"
    }

    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $PathParts = if ($UserPath) { $UserPath -split ";" } else { @() }
    if ($PathParts -notcontains $InstallDir) {
        $NewPath = if ($UserPath) { "$UserPath;$InstallDir" } else { $InstallDir }
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "==> Đã thêm $InstallDir vào User PATH"
    }

    Write-Host ""
    if ($IsUpdate) {
        if ($OldVersion -and $OldVersion -ne $ResolvedVersion) {
            Write-Host "Cập nhật hoàn tất ($OldVersion -> $ResolvedVersion) tại: $InstallDir"
        } else {
            Write-Host "Cập nhật hoàn tất ($ResolvedVersion) tại: $InstallDir"
        }
    } else {
        Write-Host "Cài đặt hoàn tất ($ResolvedVersion) tại: $InstallDir"
    }
    Write-Host "Mở terminal mới và chạy: aenode.exe"
    Write-Host "Truy cập giao diện tại: http://ae.local:8080"
}
finally {
    Remove-Item -Recurse -Force $TmpDir -ErrorAction SilentlyContinue
}
