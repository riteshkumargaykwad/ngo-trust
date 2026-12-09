# Runs every automated check of the project in order and prints a summary.
#   powershell -File scripts/verify_all.ps1
# Needs: Go, Node (npm install done in frontend/), Python 3 (+ pyyaml, openapi-spec-validator), PostgreSQL 15+ binaries.
# Checks that need a local PostgreSQL start a throwaway cluster in .tmp/ (no Docker needed).
$ErrorActionPreference = 'Continue'
$root = Split-Path $PSScriptRoot -Parent
$results = [ordered]@{}

function Run([string]$name, [scriptblock]$block) {
  Write-Host "`n=== $name"
  $global:LASTEXITCODE = 0
  & $block
  $results[$name] = ($LASTEXITCODE -eq 0)
}

Run 'Phase 1 requirement checks'  { python "$root\scripts\verify_phase1.py" | Select-Object -Last 3 }
Run 'OpenAPI spec checks'         { python "$root\scripts\verify_openapi.py" }
Run 'Design document checks'      { python "$root\scripts\verify_phase2.py" }
Run 'Go format'                   { Push-Location "$root\backend"; $bad = gofmt -l .; Pop-Location; if ($bad) { Write-Host "unformatted: $bad"; $global:LASTEXITCODE = 1 } else { Write-Host 'gofmt clean' } }
Run 'Go vet'                      { Push-Location "$root\backend"; go vet -tags integration ./...; $c = $LASTEXITCODE; Pop-Location; $global:LASTEXITCODE = $c }
Run 'Backend tests + coverage gate' { powershell -NoProfile -ExecutionPolicy Bypass -File "$root\scripts\test_backend.ps1" | Select-String '^\[|failed|service-layer' }
Run 'Frontend lint'               { Push-Location "$root\frontend"; npm run lint --silent; $c = $LASTEXITCODE; Pop-Location; $global:LASTEXITCODE = $c }
Run 'Frontend tests'              { Push-Location "$root\frontend"; npm test --silent 2>&1 | Select-String 'Test Files|Tests |-'; $c = $LASTEXITCODE; Pop-Location; $global:LASTEXITCODE = $c }
Run 'Frontend production build'   { Push-Location "$root\frontend"; npm run build --silent 2>&1 | Select-String 'built in|error'; $c = $LASTEXITCODE; Pop-Location; $global:LASTEXITCODE = $c }
Run 'Database migrations + schema tests' { powershell -NoProfile -ExecutionPolicy Bypass -File "$root\scripts\test_db.ps1" | Select-String '^\[|failed' }
Run 'End to end (DB + API + web proxy)' { powershell -NoProfile -ExecutionPolicy Bypass -File "$root\scripts\test_e2e.ps1" | Select-String '^\[FAIL|failed:' }

Write-Host "`n================ SUMMARY"
$failed = 0
foreach ($k in $results.Keys) {
  $ok = $results[$k]
  Write-Host ("{0,-6} {1}" -f $(if ($ok) { 'PASS' } else { 'FAIL' }), $k)
  if (-not $ok) { $failed++ }
}
Write-Host "Failed groups: $failed"
exit $failed
