param([string]$LynguagePath = (Join-Path $PSScriptRoot 'bin/Lynguage.exe'))

$ErrorActionPreference = 'Stop'
$workspace = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$utf8 = [System.Text.UTF8Encoding]::new($false)
$culture = [System.Globalization.CultureInfo]::InvariantCulture
$LynguagePath = (Resolve-Path -LiteralPath $LynguagePath).Path
$env:GOCACHE = Join-Path $PSScriptRoot '.cache/go-build'
$env:GOMODCACHE = Join-Path $PSScriptRoot '.cache/go-mod'
$env:GOTMPDIR = Join-Path $PSScriptRoot '.tmp'
$env:TEMP = $env:GOTMPDIR
$env:TMP = $env:GOTMPDIR
$env:GOTELEMETRY = 'off'
New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE, $env:GOTMPDIR | Out-Null

function Assert-Stage3([bool]$Condition, [string]$Label) {
    if (-not $Condition) { throw "ASSERT_FAILED: $Label" }
}

function Invoke-Stage3([string]$Name, [string]$Path, [string]$Mode, [string]$Marker) {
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
        [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage3-$Name-$Mode.stdout.txt"), $stdout, $utf8)
        [System.IO.File]::WriteAllText((Join-Path $workspace "app/data/stage3-$Name-$Mode.stderr.txt"), $stderr, $utf8)
        Assert-Stage3 ($process.ExitCode -eq 0) "$Name $Mode exit $($process.ExitCode): $stderr"
        Assert-Stage3 ($stderr.Length -eq 0) "$Name $Mode stderr: $stderr"
        Assert-Stage3 (($stdout -split '\r?\n') -contains $Marker) "$Name $Mode missing $Marker"
        return $stdout
    } finally {
        $process.Dispose()
    }
}

function Convert-ReportRow([string]$Line) {
    $parts = $Line.Split("`t")
    $row = @{ Kind = $parts[0] }
    foreach ($part in $parts[1..($parts.Length - 1)]) {
        $equals = $part.IndexOf('=')
        Assert-Stage3 ($equals -gt 0) "invalid report column: $part"
        $key = $part.Substring(0, $equals)
        Assert-Stage3 (-not $row.ContainsKey($key)) "duplicate report key: $key"
        $row[$key] = $part.Substring($equals + 1)
    }
    return $row
}

function Check-ReportOracle([string]$Path, [string]$InputPath, [int]$Count) {
    $text = [System.IO.File]::ReadAllText($Path)
    Assert-Stage3 ($text.EndsWith("`n") -and -not $text.Contains("`r")) 'report uses LF'
    Assert-Stage3 (-not $text.Contains('DIAGNOSTIC') -and -not $text.Contains('elapsed_ns')) 'timing excluded from report'
    $lines = [System.IO.File]::ReadAllLines($Path)
    Assert-Stage3 ($lines[0] -ceq "LOG_AGGREGATOR_REPORT`t1") 'report version'
    $rows = @($lines[1..($lines.Length - 1)] | ForEach-Object { Convert-ReportRow $_ })
    $totals = @($rows | Where-Object Kind -eq 'TOTAL')
    Assert-Stage3 ($totals.Count -eq 1) 'one totals row'
    Assert-Stage3 ([long]$totals[0].lines -eq $Count -and [long]$totals[0].valid -eq $Count / 100 * 92 -and [long]$totals[0].invalid -eq $Count / 100 * 8) 'oracle totals'
    $checks = @($rows | Where-Object Kind -eq 'CONSERVATION')
    Assert-Stage3 ($checks.Count -eq 1 -and $checks[0].lines -ceq 'true' -and $checks[0].services -ceq 'true' -and $checks[0].parse_errors -ceq 'true') 'reported conservation'

    # Independent arithmetic oracle over physical sequence numbers, not parsed logs.
    $expected = @{}
    for ($id = 0; $id -lt 8; $id++) {
        $expected[$id] = @{ requests = 0L; '4xx' = 0L; '5xx' = 0L; slow = 0L; anomalies = 0L; total_latency_ms = 0.0; max_latency_ms = 0.0 }
    }
    $dirtyLines = [System.Collections.Generic.List[int]]::new()
    for ($seq = 1; $seq -le $Count; $seq++) {
        $residue = $seq % 100
        if ($residue -ge 1 -and $residue -le 8) {
            $dirtyLines.Add($seq)
        } else {
            $metric = $expected[$seq % 8]
            $latency = ($seq % 4000) / 4.0
            $metric.requests++
            if ($seq % 10 -eq 1) { $metric['4xx']++ }
            if ($seq % 10 -eq 0) { $metric['5xx']++ }
            if ($latency -ge 500.0) { $metric.slow++ }
            if ($seq % 10 -eq 0 -or $latency -ge 500.0) { $metric.anomalies++ }
            $metric.total_latency_ms += $latency
            $metric.max_latency_ms = [Math]::Max($metric.max_latency_ms, $latency)
        }
    }
    $services = @($rows | Where-Object Kind -eq 'SERVICE')
    Assert-Stage3 ($services.Count -eq 8) 'eight service rows'
    $serverSum = 0L
    $slowSum = 0L
    $anomalySum = 0L
    for ($id = 0; $id -lt 8; $id++) {
        $actual = $services[$id]
        $metric = $expected[$id]
        Assert-Stage3 ([int]$actual.id -eq $id) 'ascending service order'
        foreach ($key in @('requests', '4xx', '5xx', 'slow', 'anomalies')) {
            Assert-Stage3 ([long]$actual[$key] -eq $metric[$key]) "service $id $key"
        }
        $metric.avg_latency_ms = $metric.total_latency_ms / $metric.requests
        $metric.anomaly_rate = $metric.anomalies / [double]$metric.requests
        foreach ($key in @('total_latency_ms', 'avg_latency_ms', 'max_latency_ms', 'anomaly_rate')) {
            $number = [double]::Parse($actual[$key], $culture)
            Assert-Stage3 ([Math]::Abs($number - $metric[$key]) -lt 0.000000001) "service $id $key"
        }
        $serverSum += $metric['5xx']
        $slowSum += $metric.slow
        $anomalySum += $metric.anomalies
    }
    $business = @($rows | Where-Object Kind -eq 'BUSINESS')
    Assert-Stage3 ($business.Count -eq 1 -and [long]$business[0]['5xx'] -eq $serverSum -and [long]$business[0].slow -eq $slowSum -and [long]$business[0].anomalies -eq $anomalySum) 'business totals oracle'
    $categories = @('E_FORMAT', 'E_NUMBER', 'E_SERVICE', 'E_STATUS', 'E_LATENCY_NEGATIVE', 'E_LATENCY_NONFINITE', 'E_SEQUENCE', 'E_LATENCY_RANGE')
    $errors = @($rows | Where-Object Kind -eq 'ERROR')
    Assert-Stage3 ($errors.Count -eq 8) 'eight error rows'
    for ($index = 0; $index -lt 8; $index++) {
        Assert-Stage3 ($errors[$index].code -ceq $categories[$index] -and [long]$errors[$index].count -eq $Count / 100) 'fixed error order and counts'
    }
    $samples = @($rows | Where-Object Kind -eq 'SAMPLE')
    $inputLines = [System.IO.File]::ReadAllLines($InputPath)
    Assert-Stage3 ($samples.Count -eq 16 -and $lines.Length -eq 36) 'bounded sample and report row counts'
    for ($index = 0; $index -lt 16; $index++) {
        $lineNo = $dirtyLines[$dirtyLines.Count - 16 + $index]
        $expectedCode = $categories[($lineNo % 100) - 1]
        if ($lineNo % 100 -eq 2) { $expectedCode += ':latency_ms' }
        Assert-Stage3 ([int]$samples[$index].line -eq $lineNo -and $samples[$index].code -ceq $expectedCode) 'sample chronological order and code'
        Assert-Stage3 ($samples[$index].raw -ceq $inputLines[$lineNo - 1]) 'sample preserves original record'
    }
}

$appPath = Join-Path $workspace 'app/log_aggregator.lyn'
$source = [System.IO.File]::ReadAllText($appPath)
$entry = $source.IndexOf('# APPLICATION_ENTRY', [System.StringComparison]::Ordinal)
Assert-Stage3 ($entry -ge 0) 'application entry marker'
$declarations = $source.Substring(0, $entry)
foreach ($fixture in @('sample_1k.log', 'access_100k.log')) {
    Assert-Stage3 (Test-Path -LiteralPath (Join-Path $workspace "app/data/$fixture")) "missing fixture $fixture; run verify_stage2.ps1 -IncludeStress"
}
Assert-Stage3 (-not (Test-Path -LiteralPath (Join-Path $workspace 'app/data/stage3-missing-input.log'))) 'missing-file test path must not exist'
[System.IO.File]::WriteAllBytes((Join-Path $workspace 'app/data/stage3-invalid-utf8.log'), [byte[]]@(0xff, 0xfe, 0x80))
$suitePath = Join-Path $PSScriptRoot 'stage3_suite.generated.lyn'
$cases = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'stage3_cases.lyn'))
[System.IO.File]::WriteAllText($suitePath, $declarations + $cases, $utf8)
$testOutputs = @{}
foreach ($mode in @('vm', 'transpile')) {
    $testOutputs[$mode] = Invoke-Stage3 'tests' $suitePath $mode 'STAGE3_TESTS_OK'
    Assert-Stage3 ([regex]::Matches($testOutputs[$mode], '(?m)^RUN_ERROR ').Count -eq 4) 'four fatal error status cases'
    Assert-Stage3 ([regex]::Matches($testOutputs[$mode], '(?m)^RUN_OK\r?$').Count -eq 1) 'dirty-only batch succeeds'
    Write-Output "PASS stage3 cases $mode"
}
Assert-Stage3 ($testOutputs.vm -ceq $testOutputs.transpile) 'deterministic stage3 test outputs'

$stressPath = Join-Path $PSScriptRoot 'stage3_stress.generated.lyn'
$stressEntry = "`nlet result = run_timed_pipeline(`"app/data/access_100k.log`", `"app/data/access_100k.report.txt`", 16)`nprint_run_status(result)`n"
[System.IO.File]::WriteAllText($stressPath, $declarations + $stressEntry, $utf8)
$timings = [System.Collections.Generic.List[string]]::new()
$timings.Add("dataset`tmode`telapsed_ns`telapsed_ms`treport_sha256")
foreach ($target in @(
    @{ Name = '1k'; Source = $appPath; Input = 'sample_1k.log'; Report = 'sample_1k.report.txt'; Count = 1000 },
    @{ Name = '100k'; Source = $stressPath; Input = 'access_100k.log'; Report = 'access_100k.report.txt'; Count = 100000 }
)) {
    $reportBytes = @{}
    foreach ($mode in @('vm', 'transpile')) {
        $output = Invoke-Stage3 $target.Name $target.Source $mode 'RUN_OK'
        Assert-Stage3 (-not $output.Contains('RUN_ERROR')) 'successful pipeline has no fatal status'
        $elapsedMatch = [regex]::Match($output, '(?m)^DIAGNOSTIC elapsed_ns ([0-9]+)\r?$')
        Assert-Stage3 ($elapsedMatch.Success) 'clock diagnostic present'
        $elapsedNs = [long]$elapsedMatch.Groups[1].Value
        $reportPath = Join-Path $workspace "app/data/$($target.Report)"
        $snapshotPath = Join-Path $workspace "app/data/stage3-$($target.Name)-$mode.report.txt"
        [System.IO.File]::Copy($reportPath, $snapshotPath, $true)
        Check-ReportOracle $snapshotPath (Join-Path $workspace "app/data/$($target.Input)") $target.Count
        $reportBytes[$mode] = [Convert]::ToBase64String([System.IO.File]::ReadAllBytes($snapshotPath))
        $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $snapshotPath).Hash
        $elapsedMs = ($elapsedNs / 1000000.0).ToString('F4', $culture)
        $timings.Add("$($target.Name)`t$mode`t$elapsedNs`t$elapsedMs`t$hash")
        Write-Output "PASS pipeline $($target.Name) $mode oracle; elapsed_ms=$elapsedMs"
    }
    Assert-Stage3 ($reportBytes.vm -ceq $reportBytes.transpile) "$($target.Name) report bytes identical"
    Write-Output "PASS $($target.Name) report bytes identical"
}
[System.IO.File]::WriteAllText((Join-Path $workspace 'app/data/stage3-timings.tsv'), ($timings -join "`n") + "`n", $utf8)
Write-Output 'STAGE3_VERIFIED'
