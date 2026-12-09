# End-to-end manual-test harness for Phase 2 (AC2.1 without Docker, AC2.8).
# Starts: throwaway PostgreSQL -> real API binary (auto-migrates) -> Vite dev server (proxy),
# then probes the full chain like a browser would. Stops everything at the end.
$ErrorActionPreference = 'Continue'
. "$PSScriptRoot\pg_temp.ps1"
$root     = Split-Path $PSScriptRoot -Parent
$api      = Join-Path $root '.tmp\api.exe'
$apiPort  = 18080
$webPort  = 5173
$apiBase  = "http://127.0.0.1:$apiPort"
$webBase  = "http://localhost:$webPort"
$script:fail = 0
$script:procs = @()

Add-Type -AssemblyName System.Net.Http
$script:http = New-Object System.Net.Http.HttpClient
$script:http.Timeout = [TimeSpan]::FromSeconds(10)

function Step([string]$name, [bool]$ok, [string]$detail = '') {
  if ($ok) { Write-Host "[PASS] $name" } else { Write-Host "[FAIL] $name  $detail"; $script:fail++ }
}

# Returns @{ Status; Body; Headers } and never throws on 4xx/5xx.
function Http([string]$method, [string]$url, [hashtable]$headers = @{}) {
  $req = New-Object System.Net.Http.HttpRequestMessage ([System.Net.Http.HttpMethod]::new($method), $url)
  foreach ($k in $headers.Keys) { [void]$req.Headers.TryAddWithoutValidation($k, [string]$headers[$k]) }
  try {
    $res = $script:http.SendAsync($req).GetAwaiter().GetResult()
    $body = $res.Content.ReadAsStringAsync().GetAwaiter().GetResult()
    $h = @{}
    foreach ($x in $res.Headers) { $h[$x.Key.ToLower()] = ($x.Value -join ',') }
    foreach ($x in $res.Content.Headers) { $h[$x.Key.ToLower()] = ($x.Value -join ',') }
    return @{ Status = [int]$res.StatusCode; Body = $body; Headers = $h }
  } catch {
    return @{ Status = 0; Body = $_.Exception.Message; Headers = @{} }
  }
}

function Wait-Url([string]$url, [int]$seconds = 40) {
  for ($i = 0; $i -lt $seconds * 2; $i++) {
    $r = Http 'GET' $url
    if ($r.Status -gt 0) { return $true }
    Start-Sleep -Milliseconds 500
  }
  return $false
}

function Stop-All {
  foreach ($p in $script:procs) { try { if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force } } catch {} }
  Stop-TempPg
}

try {
  Write-Host '--- build API binary'
  Push-Location "$root\backend"
  & go build -o $api ./cmd/api 2>&1 | Out-Host
  Pop-Location
  Step 'go build ./cmd/api' (Test-Path $api)

  Write-Host '--- start PostgreSQL'
  Start-TempPg
  $dbUrl = Get-TempPgUrl

  Write-Host '--- config validation: API refuses to start without DATABASE_URL'
  $env:DATABASE_URL = ''
  $env:AUTO_MIGRATE = 'false'
  $bad = Start-Process -FilePath $api -PassThru -Wait -WindowStyle Hidden -RedirectStandardOutput "$root\.tmp\bad.out" -RedirectStandardError "$root\.tmp\bad.err"
  $badOut = Get-Content "$root\.tmp\bad.out" -Raw
  Step 'API exits non-zero without DATABASE_URL' ($bad.ExitCode -ne 0)
  Step 'error message names DATABASE_URL' ($badOut -match 'DATABASE_URL is required')

  Write-Host '--- start API (auto-migrate on a fresh database)'
  $env:DATABASE_URL = $dbUrl
  $env:AUTO_MIGRATE = 'true'
  $env:PORT = "$apiPort"
  $env:APP_ENV = 'development'
  $env:APP_VERSION = '0.2.0-e2e'
  $env:CORS_ALLOWED_ORIGINS = "http://localhost:$webPort"
  $apiProc = Start-Process -FilePath $api -PassThru -WindowStyle Hidden -RedirectStandardOutput "$root\.tmp\api.out" -RedirectStandardError "$root\.tmp\api.err"
  $script:procs += $apiProc
  Step 'API became reachable' (Wait-Url "$apiBase/healthz")

  $tables = (& "$script:PgBin\psql.exe" -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -At -X -c "select count(*) from information_schema.tables where table_schema='public' and table_type='BASE TABLE'").Trim()
  Step "migrations applied automatically (tables: $tables, expected 20 incl. schema_migrations)" ($tables -eq '20')

  Write-Host '--- API probes'
  $r = Http 'GET' "$apiBase/healthz"
  Step 'GET /healthz -> 200' ($r.Status -eq 200) "status=$($r.Status)"
  $h = $r.Body | ConvertFrom-Json
  Step 'healthz reports database ok and version' (($h.database -eq 'ok') -and ($h.status -eq 'ok') -and ($h.version -eq '0.2.0-e2e')) $r.Body

  $r = Http 'GET' "$apiBase/api/v1/categories"
  Step 'GET /api/v1/categories -> 200' ($r.Status -eq 200)
  $c = $r.Body | ConvertFrom-Json
  Step 'categories: success envelope with 8 rows from the database' (($c.success -eq $true) -and ($c.data.Count -eq 8)) $r.Body
  Step 'categories sorted by name (Animal Welfare first)' ($c.data[0].name -eq 'Animal Welfare')
  Step 'response has X-Request-ID' ([bool]$r.Headers['x-request-id'])
  Step 'security headers present' (($r.Headers['x-content-type-options'] -eq 'nosniff') -and ($r.Headers['x-frame-options'] -eq 'DENY') -and ($r.Headers['content-security-policy']))
  Step 'no HSTS in development' (-not $r.Headers.ContainsKey('strict-transport-security'))

  $r = Http 'GET' "$apiBase/api/v1/categories" @{ 'X-Request-ID' = 'e2e-trace-42' }
  Step 'client X-Request-ID is echoed' ($r.Headers['x-request-id'] -eq 'e2e-trace-42')

  $r = Http 'GET' "$apiBase/api/v1/does-not-exist"
  Step 'unknown route -> 404 JSON envelope' (($r.Status -eq 404) -and ($r.Body -match 'NOT_FOUND') -and ($r.Headers['content-type'] -match 'json'))
  $r = Http 'DELETE' "$apiBase/api/v1/categories"
  Step 'wrong method -> 405' ($r.Status -eq 405)

  Write-Host '--- CORS (AC2.8)'
  $r = Http 'OPTIONS' "$apiBase/api/v1/categories" @{ 'Origin' = "http://localhost:$webPort"; 'Access-Control-Request-Method' = 'GET' }
  Step 'preflight from the frontend origin -> 204 with allow-origin' (($r.Status -eq 204) -and ($r.Headers['access-control-allow-origin'] -eq "http://localhost:$webPort")) "status=$($r.Status)"
  $r = Http 'GET' "$apiBase/api/v1/categories" @{ 'Origin' = "http://localhost:$webPort" }
  Step 'GET from the frontend origin carries allow-origin' ($r.Headers['access-control-allow-origin'] -eq "http://localhost:$webPort")
  $r = Http 'GET' "$apiBase/api/v1/categories" @{ 'Origin' = 'http://evil.example' }
  Step 'GET from an unknown origin gets no allow-origin' (-not $r.Headers.ContainsKey('access-control-allow-origin'))
  $r = Http 'OPTIONS' "$apiBase/api/v1/categories" @{ 'Origin' = 'http://evil.example'; 'Access-Control-Request-Method' = 'GET' }
  Step 'preflight from an unknown origin -> 403' ($r.Status -eq 403)

  Write-Host '--- logs (NFR-O1)'
  Http 'GET' "$apiBase/api/v1/categories?token=SECRET123&password=hunter2" @{ 'X-Request-ID' = 'log-check-1' } | Out-Null
  Start-Sleep -Milliseconds 400
  $log = Get-Content "$root\.tmp\api.out" -Raw
  Step 'log lines carry the request id' ($log -match '"request_id":"log-check-1"')
  Step 'query string secrets are not logged' (($log -notmatch 'SECRET123') -and ($log -notmatch 'hunter2'))
  Step 'logs are structured JSON' ($log -match '"msg":"request"')

  Write-Host '--- Go integration tests against the same database'
  Push-Location "$root\backend"
  $env:DATABASE_URL = $dbUrl
  $it = & go test -count=1 -tags integration ./tests/integration/... 2>&1
  $itCode = $LASTEXITCODE
  Pop-Location
  $it | Out-Host
  Step 'go test -tags integration' ($itCode -eq 0)

  Write-Host '--- frontend dev server proxies to the API (React -> Gin -> PostgreSQL)'
  $env:VITE_PROXY_TARGET = $apiBase
  $vite = Start-Process -FilePath 'node' -ArgumentList @('node_modules/vite/bin/vite.js', '--port', "$webPort", '--strictPort', '--host', 'localhost') `
    -WorkingDirectory "$root\frontend" -PassThru -WindowStyle Hidden -RedirectStandardOutput "$root\.tmp\vite.out" -RedirectStandardError "$root\.tmp\vite.err"
  $script:procs += $vite
  Step 'Vite dev server became reachable' (Wait-Url "$webBase/")
  $r = Http 'GET' "$webBase/"
  Step 'index.html served with the React root' (($r.Status -eq 200) -and ($r.Body -match 'id="root"') -and ($r.Body -match 'Trust-NGO'))
  $r = Http 'GET' "$webBase/api/v1/categories"
  $c = $null; try { $c = $r.Body | ConvertFrom-Json } catch {}
  Step 'categories via the Vite proxy (same origin, no CORS)' (($r.Status -eq 200) -and ($c.data.Count -eq 8)) "status=$($r.Status) body=$($r.Body)"
  $r = Http 'GET' "$webBase/healthz"
  Step '/healthz via the Vite proxy reports database ok' (($r.Status -eq 200) -and ($r.Body -match '"database":"ok"'))
  $r = Http 'GET' "$webBase/src/main.jsx"
  Step 'frontend source compiles (main.jsx transformed by Vite)' (($r.Status -eq 200) -and ($r.Body -match 'createRoot'))
  $r = Http 'GET' "$webBase/src/views/pages/public/HomePage.jsx"
  Step 'HomePage module compiles' (($r.Status -eq 200) -and ($r.Body -match 'useCategories'))
  $r = Http 'GET' "$webBase/src/styles/index.css"
  Step 'Tailwind CSS compiles with design tokens' (($r.Status -eq 200) -and ($r.Body -match 'primary-600|0F766E|15 118 110|15, 118, 110'))

  Write-Host '--- failure mode: database goes down while the API is running'
  Stop-TempPg
  Start-Sleep -Milliseconds 800
  $r = Http 'GET' "$apiBase/healthz"
  $h = $null; try { $h = $r.Body | ConvertFrom-Json } catch {}
  Step 'GET /healthz -> 503 when the database is down' (($r.Status -eq 503) -and ($h.status -eq 'degraded') -and ($h.database -eq 'down')) "status=$($r.Status) body=$($r.Body)"
  Step 'healthz does not leak connection details' (($r.Body -notmatch '127\.0\.0\.1') -and ($r.Body -notmatch '55432') -and ($r.Body -notmatch 'refused'))
  $r = Http 'GET' "$apiBase/api/v1/categories"
  Step 'categories -> 500 INTERNAL_ERROR with a safe message' (($r.Status -eq 500) -and ($r.Body -match 'INTERNAL_ERROR') -and ($r.Body -notmatch '127\.0\.0\.1') -and ($r.Body -notmatch 'pq|pgx|dial'))
  $r = Http 'GET' "$apiBase/healthz"
  Step 'API process is still alive after the database failure' ($r.Status -eq 503)
}
finally {
  Write-Host '--- cleanup'
  Stop-All
}
Write-Host ''
Write-Host "End-to-end checks failed: $script:fail"
exit $script:fail
