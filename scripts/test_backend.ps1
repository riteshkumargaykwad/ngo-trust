# Runs every backend test against a throwaway PostgreSQL (no Docker needed) and measures coverage.
#   - unit tests, DB-backed service tests, HTTP integration tests (tag "integration")
#   - service-layer statement coverage must be at least 70% (AC3.14 / NFR-M1)
param([int]$MinServiceCoverage = 70)
$ErrorActionPreference = 'Continue'
. "$PSScriptRoot\pg_temp.ps1"
$root = Split-Path $PSScriptRoot -Parent
$script:fail = 0
function Step([string]$name, [bool]$ok, [string]$detail = '') {
  if ($ok) { Write-Host "[PASS] $name  $detail" } else { Write-Host "[FAIL] $name  $detail"; $script:fail++ }
}

Start-TempPg
try {
  $env:DATABASE_URL = Get-TempPgUrl
  Push-Location "$root\backend"
  $cover = "$root\.tmp\cover.out"
  Write-Host '--- go test (unit + service + integration, with coverage)'
  $out = & go test -p 2 -count=1 -tags integration "-coverpkg=./internal/..." "-coverprofile=$cover" ./internal/... ./tests/... 2>&1
  $code = $LASTEXITCODE
  $out | Where-Object { "$_" -notmatch 'no test files' } | ForEach-Object { Write-Host "       $_" }
  Pop-Location
  Step 'go test ./... (tags: integration)' ($code -eq 0)

  if (Test-Path $cover) {
    # The profile has one line per code block per test binary. Merge them: a block counts as covered
    # if ANY test run executed it, and it counts once in the total.
    $blocks = @{}
    foreach ($line in (Get-Content $cover | Select-Object -Skip 1)) {
      if ($line -notmatch '^(.+?):(\d+\.\d+,\d+\.\d+) (\d+) (\d+)$') { continue }
      $key = "$($Matches[1]):$($Matches[2])"
      $n = [int]$Matches[3]; $cnt = [int]$Matches[4]
      if (-not $blocks.ContainsKey($key)) { $blocks[$key] = @($Matches[1], $n, 0) }
      if ($cnt -gt 0) { $blocks[$key][2] = 1 }
    }
    $byPkg = @{}
    foreach ($b in $blocks.Values) {
      $pkg = ($b[0] -replace '^github.com/trust-ngo/backend/', '') -replace '/[^/]+$', ''
      if (-not $byPkg.ContainsKey($pkg)) { $byPkg[$pkg] = @(0, 0) }
      $byPkg[$pkg][0] += $b[1]
      if ($b[2] -eq 1) { $byPkg[$pkg][1] += $b[1] }
    }
    Write-Host '--- statement coverage by package (all tests combined)'
    foreach ($k in ($byPkg.Keys | Sort-Object)) {
      $t = $byPkg[$k][0]; $h = $byPkg[$k][1]
      if ($t -gt 0) { Write-Host ("       {0,-36} {1,5:N1}%  ({2}/{3})" -f $k, (100.0 * $h / $t), $h, $t) }
    }
    $svc = $byPkg['internal/services']
    $pct = if ($svc -and $svc[0] -gt 0) { 100.0 * $svc[1] / $svc[0] } else { 0 }
    Step ("service-layer coverage >= $MinServiceCoverage%") ($pct -ge $MinServiceCoverage) ("{0:N1}%" -f $pct)
  } else {
    Step 'coverage profile written' $false
  }
}
finally { Stop-TempPg }
Write-Host "Backend checks failed: $script:fail"
exit $script:fail
