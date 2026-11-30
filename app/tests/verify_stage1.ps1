param(
    [string]$LynguagePath = (Join-Path $PSScriptRoot 'bin/Lynguage.exe')
)

$ErrorActionPreference = 'Stop'
$workspace = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$appSource = Join-Path $workspace 'app/log_aggregator.lyn'
$utf8 = [System.Text.UTF8Encoding]::new($false)
$source = [System.IO.File]::ReadAllText($appSource)
$marker = '# STAGE1_ENTRY'
$markerIndex = $source.IndexOf($marker, [System.StringComparison]::Ordinal)
if ($markerIndex -lt 0) { throw 'Missing stage 1 entry marker' }
$cases = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'stage1_cases.lyn'))
$suitePath = Join-Path $PSScriptRoot 'stage1_suite.generated.lyn'
[System.IO.File]::WriteAllText($suitePath, $source.Substring(0, $markerIndex) + $cases, $utf8)

# Keep compiler caches and transpilation temporary files inside app/.
$env:GOCACHE = Join-Path $PSScriptRoot '.cache/go-build'
$env:GOMODCACHE = Join-Path $PSScriptRoot '.cache/go-mod'
$env:GOTMPDIR = Join-Path $PSScriptRoot '.tmp'
$env:TEMP = $env:GOTMPDIR
$env:TMP = $env:GOTMPDIR
$env:GOTELEMETRY = 'off'
New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE, $env:GOTMPDIR | Out-Null

Push-Location $workspace
try {
    foreach ($target in @(
        @{ Name = 'demo'; Path = $appSource; Marker = 'STAGE1_DEMO_OK' },
        @{ Name = 'tests'; Path = $suitePath; Marker = 'STAGE1_TESTS_OK' }
    )) {
        $outputs = @{}
        foreach ($mode in @('vm', 'transpile')) {
            $runArgs = @('run')
            if ($mode -eq 'transpile') { $runArgs += '--transpile' }
            $runArgs += $target.Path
            $stderrPath = Join-Path $workspace "app/data/stage1-$($target.Name)-$mode.stderr.txt"
            $lines = @(& $LynguagePath @runArgs 2> $stderrPath)
            $exitCode = $LASTEXITCODE
            $output = ($lines -join "`n") + "`n"
            $outputPath = Join-Path $workspace "app/data/stage1-$($target.Name)-$mode.stdout.txt"
            [System.IO.File]::WriteAllText($outputPath, $output, $utf8)
            if ($exitCode -ne 0) {
                throw "$($target.Name) $mode failed ($exitCode): $([System.IO.File]::ReadAllText($stderrPath))"
            }
            if ((Get-Item -LiteralPath $stderrPath).Length -ne 0) { throw "$mode wrote stderr" }
            if ($lines -notcontains $target.Marker) { throw "Missing $($target.Marker) in $mode" }
            $outputs[$mode] = $output
            Write-Output "PASS $($target.Name) $mode"
        }
        if ($outputs.vm -cne $outputs.transpile) { throw "$($target.Name): VM/transpile output mismatch" }
        Write-Output "PASS $($target.Name) VM/transpile output identical"
    }
} finally {
    Pop-Location
}
