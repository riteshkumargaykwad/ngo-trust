param([switch]$KeepRunning)
# Phase 2 DB checks: AC2.2 (up/down/up) and AC2.3 (constraints, audit immutability).
$ErrorActionPreference = 'Continue'   # psql NOTICE lines go to stderr; we check exit codes instead
. "$PSScriptRoot\pg_temp.ps1"
$root = Split-Path $PSScriptRoot -Parent
$up   = "$root\backend\migrations\000001_init_schema.up.sql"
$down = "$root\backend\migrations\000001_init_schema.down.sql"
$test = "$root\backend\tests\sql\schema_test.sql"
$script:fail = 0
$psql = "$script:PgBin\psql.exe"

function Step([string]$name, [bool]$ok) {
  if ($ok) { Write-Host "[PASS] $name" } else { Write-Host "[FAIL] $name"; $script:fail++ }
}
function RunFile([string]$file) {
  $out = & $psql -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -v ON_ERROR_STOP=1 -X -f $file 2>&1
  return @{ Code = $LASTEXITCODE; Out = $out }
}
function TableCount {
  return (& $psql -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -At -X -c "select count(*) from information_schema.tables where table_schema='public'").Trim()
}
function ShowTests($r) {
  $r.Out | Where-Object { "$_" -match 'PASS|TEST FAILED|ALL SQL|ERROR' } | ForEach-Object { Write-Host "       $_" }
}

Start-TempPg
try {
  $r = RunFile $up
  Step 'migration UP on empty DB' ($r.Code -eq 0)
  if ($r.Code -ne 0) { $r.Out | ForEach-Object { Write-Host "       $_" } }
  Write-Host "       tables after up: $(TableCount)"

  $r = RunFile $test
  ShowTests $r
  Step 'SQL schema tests (first run)' ($r.Code -eq 0)

  $r = RunFile $down
  Step 'migration DOWN' ($r.Code -eq 0)
  $n = TableCount
  Step "no tables left after down (found $n)" ($n -eq '0')

  $r = RunFile $up
  Step 'migration UP again' ($r.Code -eq 0)
  $r = RunFile $test
  Step 'SQL schema tests (after up-down-up)' ($r.Code -eq 0)
}
finally {
  if (-not $KeepRunning) { Stop-TempPg }
}
Write-Host "DB checks failed: $script:fail"
exit $script:fail
