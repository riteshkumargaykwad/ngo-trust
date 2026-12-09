# Helpers to run a throwaway local PostgreSQL cluster for tests (no Docker needed).
# Usage: . scripts/pg_temp.ps1 ; Start-TempPg ; ...psql... ; Stop-TempPg
$script:PgBin  = 'C:\Program Files\PostgreSQL\18\bin'
$script:PgPort = 55432
$script:Tmp    = Join-Path (Split-Path $PSScriptRoot -Parent) '.tmp'
$script:PgData = Join-Path $script:Tmp 'pgdata'
$script:PgLog  = Join-Path $script:Tmp 'pg.log'

function Start-TempPg {
  $ErrorActionPreference = 'Continue'   # native tools write notices to stderr
  if (Test-Path $script:PgData) {
    & "$script:PgBin\pg_ctl.exe" stop -D $script:PgData -m immediate *> $null
    Remove-Item -Recurse -Force $script:PgData
  }
  New-Item -ItemType Directory -Force -Path $script:Tmp | Out-Null
  & "$script:PgBin\initdb.exe" -D $script:PgData -U postgres --auth=trust -E UTF8 --locale=C *> $null
  if ($LASTEXITCODE -ne 0) { throw 'initdb failed' }
  # Start the server detached (Start-Process) so it does not keep our output pipes open.
  Start-Process -FilePath "$script:PgBin\postgres.exe" `
    -ArgumentList @('-D', "`"$script:PgData`"", '-p', "$script:PgPort", '-c', 'listen_addresses=127.0.0.1') `
    -RedirectStandardError $script:PgLog -RedirectStandardOutput (Join-Path $script:Tmp 'pg.out') -WindowStyle Hidden | Out-Null
  $ready = $false
  for ($i = 0; $i -lt 40; $i++) {
    & "$script:PgBin\pg_isready.exe" -h 127.0.0.1 -p $script:PgPort -t 2 *> $null
    if ($LASTEXITCODE -eq 0) { $ready = $true; break }
    Start-Sleep -Milliseconds 500
  }
  if (-not $ready) { throw "Postgres did not become ready. See $script:PgLog" }
  & "$script:PgBin\createdb.exe" -h 127.0.0.1 -p $script:PgPort -U postgres trustngo
  if ($LASTEXITCODE -ne 0) { throw 'createdb failed' }
}

function Stop-TempPg {
  $ErrorActionPreference = 'Continue'
  & "$script:PgBin\pg_ctl.exe" stop -D $script:PgData -m immediate *> $null
}

function Get-TempPgUrl { "postgres://postgres@127.0.0.1:$($script:PgPort)/trustngo?sslmode=disable" }
