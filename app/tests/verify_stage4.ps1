param([string]$LynguagePath = (Join-Path $PSScriptRoot 'bin/Lynguage.exe'))

$ErrorActionPreference = 'Stop'
$workspace = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$utf8 = [System.Text.UTF8Encoding]::new($false)
$culture = [System.Globalization.CultureInfo]::InvariantCulture
$env:GOCACHE = Join-Path $PSScriptRoot '.cache/go-build'
$env:GOMODCACHE = Join-Path $PSScriptRoot '.cache/go-mod'
$env:GOTMPDIR = Join-Path $PSScriptRoot '.tmp'
$env:TEMP = $env:GOTMPDIR
$env:TMP = $env:GOTMPDIR
$env:GOTELEMETRY = 'off'
New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE, $env:GOTMPDIR, (Split-Path $LynguagePath -Parent) | Out-Null
if (-not (Test-Path -LiteralPath $LynguagePath)) {
    Push-Location $workspace
    try {
        & go build -o $LynguagePath ./cmd/lynguage
        if ($LASTEXITCODE -ne 0) { throw 'Unable to build local Lynguage executable' }
    } finally { Pop-Location }
}
$LynguagePath = (Resolve-Path -LiteralPath $LynguagePath).Path
$appPath = Join-Path $workspace 'app/log_aggregator.lyn'
$appHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $appPath).Hash

function Assert-Acceptance([bool]$Condition, [string]$Label) {
    if (-not $Condition) { throw "ASSERT_FAILED: $Label" }
}

function Invoke-Acceptance([string]$Name, [string]$Path, [string]$Mode, [string]$Marker = '', [int]$ExpectedExit = 0, [bool]$BackendFailure = $false) {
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
        $outTask = $process.StandardOutput.ReadToEndAsync()
        $errTask = $process.StandardError.ReadToEndAsync()
        $process.WaitForExit()
        $stdout = $outTask.GetAwaiter().GetResult()
        $stderr = $errTask.GetAwaiter().GetResult()
        [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage4-$Name-$Mode.stdout.txt"), $stdout, $utf8)
        [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage4-$Name-$Mode.stderr.txt"), $stderr, $utf8)
        Assert-Acceptance ($process.ExitCode -eq $ExpectedExit) "$Name $Mode exit $($process.ExitCode): $stderr"
        if ($ExpectedExit -eq 0) {
            Assert-Acceptance ($stderr.Length -eq 0) "$Name $Mode unexpected stderr: $stderr"
            Assert-Acceptance (($stdout -split '\r?\n') -contains $Marker) "$Name $Mode missing $Marker"
        } elseif ($BackendFailure) {
            Assert-Acceptance ($stdout.Length -eq 0 -and $stderr -match 'too many return values') "$Name reproduces known backend build failure"
        } else {
            Assert-Acceptance ($stdout.Length -eq 0 -and $stderr -match '\.lyn:\s*\d+:\d+:') "$Name rejected before execution with source location"
        }
        return [pscustomobject]@{ Stdout = $stdout; Stderr = $stderr; ExitCode = $process.ExitCode }
    } finally { $process.Dispose() }
}

function Write-Combined([string]$Name, [string]$Prefix, [string]$Tail) {
    $path = Join-Path $PSScriptRoot "stage4_$Name.generated.lyn"
    [System.IO.File]::WriteAllText($path, $Prefix + "`n" + $Tail, $utf8)
    return $path
}

function Report-Rows([string]$Path, [string]$Kind) {
    foreach ($line in [System.IO.File]::ReadAllLines($Path)) {
        $parts = $line.Split("`t")
        if ($parts[0] -ceq $Kind) {
            $row = @{}
            foreach ($part in $parts[1..($parts.Length - 1)]) {
                $eq = $part.IndexOf('=')
                Assert-Acceptance ($eq -gt 0) 'report key-value field'
                $row[$part.Substring(0, $eq)] = $part.Substring($eq + 1)
            }
            $row
        }
    }
}

function Check-RandomOracle([string]$InputPath, [string]$ReportPath) {
    $inputLines = [System.IO.File]::ReadAllLines($InputPath)
    Assert-Acceptance ($inputLines.Length -eq 10000) 'random input line count'
    $expected = @{}
    for ($id = 0; $id -lt 8; $id++) {
        $expected[$id] = @{ requests = 0L; '4xx' = 0L; '5xx' = 0L; slow = 0L; anomalies = 0L; total_latency_ms = 0.0; max_latency_ms = 0.0 }
    }
    $latencies = [System.Collections.Generic.HashSet[double]]::new()
    for ($index = 0; $index -lt 10000; $index++) {
        $residue = ($index + 1) % 100
        if ($residue -eq 0 -or $residue -gt 8) {
            $parts = $inputLines[$index].Split('|')
            Assert-Acceptance ($parts.Length -eq 4 -and [int]$parts[0] -eq $index + 1) 'random normal record shape'
            $id = [int]$parts[1]
            $code = [int]$parts[2]
            $latency = [double]::Parse($parts[3], $culture)
            Assert-Acceptance ($id -ge 0 -and $id -le 7 -and $code -in @(200, 404, 503)) 'random normal fields'
            Assert-Acceptance ($latency -ge 0 -and $latency -lt 1000 -and ($latency * 4) % 1 -eq 0) 'random latency'
            $latencies.Add($latency) | Out-Null
            $metric = $expected[$id]
            $metric.requests++
            if ($code -eq 404) { $metric['4xx']++ }
            if ($code -eq 503) { $metric['5xx']++ }
            if ($latency -ge 500) { $metric.slow++ }
            if ($code -eq 503 -or $latency -ge 500) { $metric.anomalies++ }
            $metric.total_latency_ms += $latency
            $metric.max_latency_ms = [Math]::Max($metric.max_latency_ms, $latency)
        }
    }
    Assert-Acceptance ($latencies.Count -gt 1) 'random fields vary'
    $services = @(Report-Rows $ReportPath 'SERVICE')
    Assert-Acceptance ($services.Count -eq 8) 'random services present'
    for ($id = 0; $id -lt 8; $id++) {
        $actual = $services[$id]
        $metric = $expected[$id]
        Assert-Acceptance ([int]$actual.id -eq $id) 'random report sorted'
        foreach ($key in @('requests', '4xx', '5xx', 'slow', 'anomalies')) {
            Assert-Acceptance ([long]$actual[$key] -eq $metric[$key]) "random service $id $key"
        }
        $metric.avg_latency_ms = $metric.total_latency_ms / $metric.requests
        $metric.anomaly_rate = $metric.anomalies / [double]$metric.requests
        foreach ($key in @('total_latency_ms', 'avg_latency_ms', 'max_latency_ms', 'anomaly_rate')) {
            Assert-Acceptance ([Math]::Abs([double]::Parse($actual[$key], $culture) - $metric[$key]) -lt 0.000000001) "random service $id $key"
        }
    }
    $total = @(Report-Rows $ReportPath 'TOTAL')[0]
    Assert-Acceptance ($total.lines -eq '10000' -and $total.valid -eq '9200' -and $total.invalid -eq '800') 'random report totals'
    $checks = @(Report-Rows $ReportPath 'CONSERVATION')[0]
    Assert-Acceptance ($checks.lines -eq 'true' -and $checks.services -eq 'true' -and $checks.parse_errors -eq 'true') 'random report conservation'
    $errors = @(Report-Rows $ReportPath 'ERROR')
    Assert-Acceptance ($errors.Count -eq 8) 'random error categories'
    foreach ($errorRow in $errors) { Assert-Acceptance ($errorRow.count -eq '100') 'random error category count' }
}

# Re-run every preceding stage; the stress generator creates a fresh canonical input.
$regressions = @()
foreach ($stage in @(1, 2, 3)) {
    $script = Join-Path $PSScriptRoot "verify_stage$stage.ps1"
    $regressionArgs = @{ LynguagePath = $LynguagePath }
    if ($stage -eq 2) { $regressionArgs.IncludeStress = $true }
    $output = @(& $script @regressionArgs)
    [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage4-regression-stage$stage.txt"), ($output -join "`n") + "`n", $utf8)
    Assert-Acceptance (($output -join "`n") -notmatch 'FAIL') "stage $stage regression"
    $regressions += [pscustomobject]@{ Stage = $stage; Status = 'PASS' }
    Write-Output "PASS full regression stage $stage"
}

$source = [System.IO.File]::ReadAllText($appPath)
$entry = $source.IndexOf('# APPLICATION_ENTRY', [System.StringComparison]::Ordinal)
Assert-Acceptance ($entry -gt 0) 'application entry marker'
$declarations = $source.Substring(0, $entry)
$generatorSource = [System.IO.File]::ReadAllText((Join-Path $workspace 'app/scripts/generate_logs.lyn'))
$generatorEntry = $generatorSource.IndexOf('# GENERATOR_ENTRY', [System.StringComparison]::Ordinal)
Assert-Acceptance ($generatorEntry -gt 0) 'generator entry marker'
$randomGenerator = Write-Combined 'random_generator' $generatorSource.Substring(0, $generatorEntry) 'generate_logs("app/data/stage4-random-10k.log", 10000, true).unwrap()
println("RANDOM_GENERATED")'
Invoke-Acceptance 'random-generator' $randomGenerator 'vm' 'RANDOM_GENERATED' | Out-Null
$randomPath = Join-Path $workspace 'app/data/stage4-random-10k.log'
$randomHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $randomPath).Hash
$randomPipeline = Write-Combined 'random_pipeline' $declarations 'let result = run_timed_pipeline("app/data/stage4-random-10k.log", "app/data/stage4-random.report.txt", 16)
print_run_status(result)'
$randomSuite = Write-Combined 'acceptance' $declarations ([System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'stage4_acceptance.lyn')))
$randomReports = @{}
foreach ($mode in @('vm', 'transpile')) {
    Invoke-Acceptance 'random-pipeline' $randomPipeline $mode 'RUN_OK' | Out-Null
    $reportPath = Join-Path $workspace 'app/data/stage4-random.report.txt'
    $snapshotPath = Join-Path $workspace "app/data/stage4-random-$mode.report.txt"
    [System.IO.File]::Copy($reportPath, $snapshotPath, $true)
    Check-RandomOracle $randomPath $snapshotPath
    $randomReports[$mode] = [Convert]::ToBase64String([System.IO.File]::ReadAllBytes($snapshotPath))
    Assert-Acceptance ((Get-FileHash -Algorithm SHA256 -LiteralPath $randomPath).Hash -ceq $randomHash) 'fixed random input unchanged'
    Invoke-Acceptance 'acceptance' $randomSuite $mode 'STAGE4_ACCEPTANCE_OK' | Out-Null
    Write-Output "PASS fixed random input, independent oracle and runtime boundaries $mode"
}
Assert-Acceptance ($randomReports.vm -ceq $randomReports.transpile) 'random report bytes identical'

$negativeResults = @()
foreach ($mode in @('vm', 'transpile')) {
    Invoke-Acceptance 'static-controls' (Join-Path $PSScriptRoot 'stage4_static_controls.lyn') $mode 'STATIC_CONTROLS_OK' | Out-Null
    foreach ($case in @(
        @{ Name = 'const'; File = 'stage4_const_rejected.lyn'; Pattern = 'cannot assign to field .*const binding' },
        @{ Name = 'question'; File = 'stage4_question_rejected.lyn'; Pattern = '\? error type str does not match enclosing Result error type int' }
    )) {
        $result = Invoke-Acceptance "negative-$($case.Name)" (Join-Path $PSScriptRoot $case.File) $mode '' 1
        Assert-Acceptance ($result.Stderr -match $case.Pattern) "$($case.Name) intended type-check failure"
        $negativeResults += [pscustomobject]@{ Case = $case.Name; Mode = $mode; ExitCode = $result.ExitCode; Diagnostic = $result.Stderr.Trim() }
        Write-Output "PASS compile-time rejection $($case.Name) $mode"
    }
}

$probePath = Join-Path $PSScriptRoot 'stage4_try_result_boundary.lyn'
Invoke-Acceptance 'try-result-boundary' $probePath 'vm' 'PROBE_TRY' | Out-Null
$knownBoundary = Invoke-Acceptance 'try-result-boundary' $probePath 'transpile' '' 1 $true
Write-Output 'CONFIRMED known backend limitation: try/catch and ? in one function'

$benchmarkPath = Write-Combined 'benchmark' $declarations ([System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'stage4_benchmark.lyn')))
$referencePath = Join-Path $workspace 'app/data/access_100k.report.txt'
$referenceBytes = [Convert]::ToBase64String([System.IO.File]::ReadAllBytes($referencePath))
$benchmarkRows = @()
$benchmarkStats = @()
foreach ($mode in @('vm', 'transpile')) {
    $result = Invoke-Acceptance 'benchmark' $benchmarkPath $mode 'STAGE4_BENCHMARK_OK'
    $matches = [regex]::Matches($result.Stdout, 'BENCH_ROUND ([0-9]+)\r?\nDIAGNOSTIC elapsed_ns ([0-9]+)')
    Assert-Acceptance ($matches.Count -eq 12) 'five warmups and seven measured rounds'
    $values = @()
    for ($index = 0; $index -lt 12; $index++) {
        Assert-Acceptance ([int]$matches[$index].Groups[1].Value -eq $index) 'benchmark round sequence'
        $ns = [long]$matches[$index].Groups[2].Value
        Assert-Acceptance ($ns -gt 0) 'positive elapsed time'
        $ms = $ns / 1000000.0
        $benchmarkRows += [pscustomobject]@{ Mode = $mode; Round = $index; Warmup = ($index -lt 5); ElapsedNs = $ns; ElapsedMs = $ms }
        if ($index -ge 5) { $values += $ms }
    }
    $saved = Join-Path $workspace 'app/data/stage4-benchmark.report.txt'
    Assert-Acceptance ([Convert]::ToBase64String([System.IO.File]::ReadAllBytes($saved)) -ceq $referenceBytes) 'benchmark final report bytes'
    [System.IO.File]::Copy($saved, (Join-Path $workspace "app/data/stage4-benchmark-$mode.report.txt"), $true)
    $sorted = @($values | Sort-Object)
    $mean = ($values | Measure-Object -Average).Average
    $variance = 0.0
    foreach ($value in $values) { $variance += [Math]::Pow($value - $mean, 2) }
    $sd = [Math]::Sqrt($variance / $values.Count)
    $benchmarkStats += [pscustomobject]@{ Mode = $mode; Rounds = 7; MeanMs = $mean; MedianMs = $sorted[3]; MinMs = $sorted[0]; MaxMs = $sorted[6]; StddevMs = $sd; CvPercent = 100.0 * $sd / $mean }
    Write-Output "PASS benchmark ${mode}: seven rounds and every report unchanged"
}
$benchmarkRows | Export-Csv -LiteralPath (Join-Path $workspace 'app/data/stage4-benchmark.tsv') -Delimiter "`t" -NoTypeInformation -Encoding utf8
Assert-Acceptance ((Get-FileHash -Algorithm SHA256 -LiteralPath $appPath).Hash -ceq $appHash) 'application source unchanged during acceptance'
$manifest = @(
    Get-Item -LiteralPath $appPath
    Get-ChildItem -LiteralPath (Join-Path $workspace 'app/scripts'), $PSScriptRoot -File | Where-Object { $_.Extension -in @('.lyn', '.ps1') -and $_.Name -notlike '*.generated.lyn' }
) | Sort-Object FullName | ForEach-Object {
    $lines = [System.IO.File]::ReadAllLines($_.FullName)
    [pscustomobject]@{
        Path = $_.FullName.Substring($workspace.Length + 1).Replace('\', '/')
        TotalLines = $lines.Length
        NonblankNoncommentLines = @($lines | Where-Object { $_.Trim() -ne '' -and -not $_.TrimStart().StartsWith('#') }).Count
    }
}
$goVersion = (& go version) -join ' '
$evidence = [ordered]@{
    Status = 'PASS'; AcceptanceDate = '2026-11-30'; Timezone = 'America/Los_Angeles'
    Environment = @{ OS = [System.Runtime.InteropServices.RuntimeInformation]::OSDescription; Architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString(); LogicalProcessors = [Environment]::ProcessorCount; Processor = $env:PROCESSOR_IDENTIFIER; Go = $goVersion; PowerShell = $PSVersionTable.PSVersion.ToString(); LynguageSha256 = (Get-FileHash -Algorithm SHA256 -LiteralPath $LynguagePath).Hash }
    ApplicationSha256 = $appHash; Manifest = @($manifest); Regressions = $regressions
    Random = @{ Lines = 10000; Valid = 9200; Invalid = 800; EachError = 100; InputSha256 = $randomHash; ReportSha256 = (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $workspace 'app/data/stage4-random-vm.report.txt')).Hash; BytesIdentical = $true; IndependentOracle = 'PASS' }
    StaticRejections = $negativeResults; RuntimeBoundaries = 'PASS'
    KnownBackendLimitations = @(@{ Case = 'try/catch and ? in the same Result-returning function'; VM = 'PASS'; Transpile = 'Go build failure'; Diagnostic = $knownBoundary.Stderr.Trim(); ApplicationAffected = $false })
    DeterministicTimings = @(Import-Csv -LiteralPath (Join-Path $workspace 'app/data/stage3-timings.tsv') -Delimiter "`t")
    Benchmark = @{ WarmupRounds = 5; MeasuredRounds = 7; Rows = $benchmarkRows; Statistics = $benchmarkStats; EveryReportIdentical = $true }
}
[System.IO.File]::WriteAllText((Join-Path $workspace 'app/data/stage4-acceptance-evidence.json'), ($evidence | ConvertTo-Json -Depth 10) + "`n", $utf8)
Write-Output 'STAGE4_VERIFIED'
