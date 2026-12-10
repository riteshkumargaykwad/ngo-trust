# Stops everything started by scripts/dev_start.ps1. Your data in .dev\pgdata is kept.
# Add -Reset to also delete the database, uploads and caught emails (a clean start next time).
param([switch]$Reset)
$ErrorActionPreference = 'Continue'
$root = Split-Path $PSScriptRoot -Parent
$dev = Join-Path $root '.dev'
$pidFile = Join-Path $dev 'pids.txt'
$pgBin = 'C:\Program Files\PostgreSQL\18\bin'
if (Test-Path (Join-Path $dev 'pgdata\PG_VERSION')) { & "$pgBin\pg_ctl.exe" stop -D (Join-Path $dev 'pgdata') -m fast *> $null }
if (Test-Path $pidFile) {
  # only stop processes that are still ours: a stale pid file must never kill an unrelated program that reused a pid
  foreach ($id in (Get-Content $pidFile)) { if ($id) { $proc = Get-Process -Id ([int]$id) -ErrorAction SilentlyContinue; if ($proc -and $proc.ProcessName -in 'postgres', 'api', 'python', 'node') { try { Stop-Process -Id $proc.Id -Force -ErrorAction Stop } catch {} } } }
  Remove-Item $pidFile -Force
}
# vite starts a child process of its own
Get-CimInstance Win32_Process -Filter "Name='node.exe'" -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -match 'vite.js --port 5180' } | ForEach-Object { try { Stop-Process -Id $_.ProcessId -Force } catch {} }
if ($Reset -and (Test-Path $dev)) { Start-Sleep -Seconds 1; Remove-Item -Recurse -Force $dev; Write-Host 'Local data deleted.' }
Write-Host 'Stopped.'
