[CmdletBinding()]
param(
    [string] $InstallDir = (Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) 'Lynguage\bin'),
    [bool] $ConfigureUserEnvironment = $true
)

$ErrorActionPreference = 'Stop'

function Test-PathEntry {
    param(
        [string[]] $Entries,
        [string] $Candidate
    )

    $normalizedCandidate = $Candidate.Trim().TrimEnd('\', '/')
    foreach ($entry in $Entries) {
        if ($entry.Trim().TrimEnd('\', '/').Equals($normalizedCandidate, [StringComparison]::OrdinalIgnoreCase)) {
            return $true
        }
    }
    return $false
}

$go = Get-Command go -ErrorAction SilentlyContinue
if ($null -eq $go) {
    throw '找不到 Go 工具链。请先安装 Go 1.22 或更高版本，并确保 go 命令位于 PATH 中。'
}

$repositoryRoot = Split-Path -Parent $PSScriptRoot
$installDirectory = [IO.Path]::GetFullPath($InstallDir)
New-Item -ItemType Directory -Force -Path $installDirectory | Out-Null

$executable = Join-Path $installDirectory 'Lynguage.exe'
Push-Location $repositoryRoot
try {
    & $go.Source build -trimpath -o $executable ./cmd/lynguage
    if ($LASTEXITCODE -ne 0) {
        throw "构建 Lynguage 失败，go build 退出码为 $LASTEXITCODE。"
    }
}
finally {
    Pop-Location
}

if ($ConfigureUserEnvironment) {
    [Environment]::SetEnvironmentVariable('LYNGUAGE_HOME', $installDirectory, 'User')

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $entries = @($userPath -split ';' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    if (-not (Test-PathEntry -Entries $entries -Candidate $installDirectory)) {
        $updatedPath = (@($entries) + $installDirectory) -join ';'
        [Environment]::SetEnvironmentVariable('Path', $updatedPath, 'User')
    }
}

Write-Host "Lynguage 已安装到 $executable"
if ($ConfigureUserEnvironment) {
    Write-Host '已设置用户变量 LYNGUAGE_HOME，并将安装目录加入用户 PATH。'
    Write-Host '请打开一个新终端，然后运行：Lynguage --help'
} else {
    Write-Host "未修改用户环境变量。可以直接运行：& '$executable' --help"
}
