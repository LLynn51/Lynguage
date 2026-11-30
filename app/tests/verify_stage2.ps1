param(
    [string]$LynguagePath = (Join-Path $PSScriptRoot 'bin/Lynguage.exe'),
    [switch]$IncludeStress
)

$ErrorActionPreference = 'Stop'
$workspace = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$utf8 = [System.Text.UTF8Encoding]::new($false)
$LynguagePath = (Resolve-Path -LiteralPath $LynguagePath).Path

function Read-Declarations([string]$Path, [string]$Marker) {
    $text = [System.IO.File]::ReadAllText($Path)
    $index = $text.IndexOf($Marker, [System.StringComparison]::Ordinal)
    if ($index -lt 0) { throw "Missing entry marker $Marker in $Path" }
    return $text.Substring(0, $index)
}

function Invoke-LynCapture([string]$Name, [string]$Path, [string]$Mode, [string]$Marker) {
    $process = [System.Diagnostics.Process]::new()
    $process.StartInfo.FileName = $LynguagePath
    $process.StartInfo.WorkingDirectory = $workspace
    $process.StartInfo.UseShellExecute = $false
    $process.StartInfo.CreateNoWindow = $true
    $process.StartInfo.RedirectStandardOutput = $true
    $process.StartInfo.RedirectStandardError = $true
    $process.StartInfo.StandardOutputEncoding = $utf8
    $process.StartInfo.StandardErrorEncoding = $utf8
    $process.StartInfo.ArgumentList.Add('run')
    if ($Mode -eq 'transpile') { $process.StartInfo.ArgumentList.Add('--transpile') }
    $process.StartInfo.ArgumentList.Add($Path)
    try {
        $process.Start() | Out-Null
        $stdoutTask = $process.StandardOutput.ReadToEndAsync()
        $stderrTask = $process.StandardError.ReadToEndAsync()
        $process.WaitForExit()
        $stdout = $stdoutTask.GetAwaiter().GetResult()
        $stderr = $stderrTask.GetAwaiter().GetResult()
        [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage2-$Name-$Mode.stdout.txt"), $stdout, $utf8)
        [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage2-$Name-$Mode.stderr.txt"), $stderr, $utf8)
        if ($process.ExitCode -ne 0) { throw "$Name $Mode failed ($($process.ExitCode)): $stderr" }
        if ($stderr.Length -ne 0) { throw "$Name $Mode wrote stderr: $stderr" }
        if (($stdout -split '\r?\n') -notcontains $Marker) { throw "Missing $Marker in $Name $Mode" }
        return $stdout
    } finally {
        $process.Dispose()
    }
}

# All caches, generated test programs, and process temporaries stay inside app/.
$env:GOCACHE = Join-Path $PSScriptRoot '.cache/go-build'
$env:GOMODCACHE = Join-Path $PSScriptRoot '.cache/go-mod'
$env:GOTMPDIR = Join-Path $PSScriptRoot '.tmp'
$env:TEMP = $env:GOTMPDIR
$env:TMP = $env:GOTMPDIR
$env:GOTELEMETRY = 'off'
New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE, $env:GOTMPDIR | Out-Null

$generatorPath = Join-Path $workspace 'app/scripts/generate_logs.lyn'
$generator = Read-Declarations $generatorPath '# GENERATOR_ENTRY'
$application = Read-Declarations (Join-Path $workspace 'app/log_aggregator.lyn') '# APPLICATION_ENTRY'
$cases = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'stage2_cases.lyn'))
$suite = $application + $generator + $cases
if ($IncludeStress) { $suite += "`ncheck_fixture(`"app/data/access_100k.log`", 100000, true).unwrap()`n" }
$suitePath = Join-Path $PSScriptRoot 'stage2_suite.generated.lyn'
[System.IO.File]::WriteAllText($suitePath, $suite, $utf8)

$targets = @(@{ Name = 'generator'; Path = $generatorPath; Marker = 'GENERATED sample_1k.log 1000'; Fixture = 'sample_1k.log' })
if ($IncludeStress) {
    $stressPath = Join-Path $PSScriptRoot 'stage2_stress.generated.lyn'
    $stressEntry = "`ngenerate_logs(`"app/data/access_100k.log`", 100000, false).unwrap()`nprintln(`"GENERATED access_100k.log 100000`")`n"
    [System.IO.File]::WriteAllText($stressPath, $generator + $stressEntry, $utf8)
    $targets += @{ Name = 'stress-generator'; Path = $stressPath; Marker = 'GENERATED access_100k.log 100000'; Fixture = 'access_100k.log' }
}
$targets += @{ Name = 'tests'; Path = $suitePath; Marker = 'STAGE2_TESTS_OK'; Fixture = '' }

foreach ($target in $targets) {
    $outputs = @{}
    $hashes = @{}
    foreach ($mode in @('vm', 'transpile')) {
        $outputs[$mode] = Invoke-LynCapture $target.Name $target.Path $mode $target.Marker
        if ($target.Fixture) {
            $hashes[$mode] = (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $workspace "app/data/$($target.Fixture)")).Hash
        }
        Write-Output "PASS $($target.Name) $mode"
    }
    if ($outputs.vm -cne $outputs.transpile) { throw "$($target.Name): stdout mismatch" }
    if ($target.Fixture -and $hashes.vm -cne $hashes.transpile) { throw "$($target.Name): fixture bytes mismatch" }
    Write-Output "PASS $($target.Name) VM/transpile identical"
}
