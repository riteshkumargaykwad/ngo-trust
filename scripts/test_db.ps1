param([switch]$KeepRunning)
# Database checks: migrations up/down/up (AC2.2) and constraints, audit immutability (AC2.3).
# Applies every migration in backend/migrations in order, and reverts them in reverse order.
$ErrorActionPreference = 'Continue'   # psql NOTICE lines go to stderr; we check exit codes instead
. "$PSScriptRoot\pg_temp.ps1"
$root  = Split-Path $PSScriptRoot -Parent
$ups   = Get-ChildItem "$root\backend\migrations\*.up.sql"   | Sort-Object Name
$downs = Get-ChildItem "$root\backend\migrations\*.down.sql" | Sort-Object Name -Descending
$test  = "$root\backend\tests\sql\schema_test.sql"
$script:fail = 0
$psql = "$script:PgBin\psql.exe"

function Step([string]$name, [bool]$ok) {
  if ($ok) { Write-Host "[PASS] $name" } else { Write-Host "[FAIL] $name"; $script:fail++ }
}
function RunFile([string]$file) {
  $out = & $psql -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -v ON_ERROR_STOP=1 -X -f $file 2>&1
  return @{ Code = $LASTEXITCODE; Out = $out }
}
function ApplyAll($files, [string]$label) {
  foreach ($f in $files) {
    $r = RunFile $f.FullName
    Step "$label $($f.Name)" ($r.Code -eq 0)
    if ($r.Code -ne 0) { $r.Out | ForEach-Object { Write-Host "       $_" } }
  }
}
function TableCount {
  return (& $psql -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -At -X -c "select count(*) from information_schema.tables where table_schema='public'").Trim()
}
function ShowTests($r) {
  $r.Out | Where-Object { "$_" -match 'TEST FAILED|ALL SQL|ERROR' } | ForEach-Object { Write-Host "       $_" }
}

Start-TempPg
try {
  ApplyAll $ups 'UP'
  Write-Host "       tables after up: $(TableCount)"

  $r = RunFile $test
  ShowTests $r
  $passes = ($r.Out | Where-Object { "$_" -match 'NOTICE:  PASS' }).Count
  Step "SQL schema tests (first run, $passes checks)" ($r.Code -eq 0)

  ApplyAll $downs 'DOWN'
  $n = TableCount
  Step "no tables left after down (found $n)" ($n -eq '0')

  ApplyAll $ups 'UP again'
  $r = RunFile $test
  Step 'SQL schema tests (after up-down-up)' ($r.Code -eq 0)
}
finally {
  if (-not $KeepRunning) { Stop-TempPg }
}
Write-Host "DB checks failed: $script:fail"
exit $script:fail
