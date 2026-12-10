# Starts the whole app on this machine WITHOUT Docker, for trying it by hand.
#   powershell -File scripts/dev_start.ps1            start everything (data is kept between runs)
#   powershell -File scripts/dev_start.ps1 -Seed      also create demo accounts, an approved NGO and a live campaign
#   powershell -File scripts/dev_stop.ps1             stop everything
# Starts: PostgreSQL (port 55433, data in .dev\pgdata) -> API (8081) -> mail catcher -> web app (5180).
# Emails are caught by a tiny local SMTP server and written to .dev\mail.txt (stands in for Mailpit).
param([switch]$Seed)
$ErrorActionPreference = 'Continue'
$root = Split-Path $PSScriptRoot -Parent
$dev = Join-Path $root '.dev'
$pgBin = 'C:\Program Files\PostgreSQL\18\bin'
$pgData = Join-Path $dev 'pgdata'
$pgPort = 55433
$apiPort = 8081
$webPort = 5180
$smtpPort = 11025
$apiBase = "http://127.0.0.1:$apiPort"
New-Item -ItemType Directory -Force -Path $dev | Out-Null
$pidFile = Join-Path $dev 'pids.txt'

function Port-Open([int]$p) { foreach ($a in @(@('127.0.0.1', 'InterNetwork'), @('::1', 'InterNetworkV6'))) { try { $c = New-Object System.Net.Sockets.TcpClient ([System.Net.Sockets.AddressFamily]$a[1]); $c.Connect($a[0], $p); $c.Close(); return $true } catch {} }; return $false }
function Wait-Port([int]$p, [int]$sec = 40) { for ($i = 0; $i -lt $sec * 2; $i++) { if (Port-Open $p) { return $true }; Start-Sleep -Milliseconds 500 }; return $false }

if (Test-Path $pidFile) { Write-Host 'Already started? Run scripts\dev_stop.ps1 first.' -ForegroundColor Yellow; exit 1 }
foreach ($p in $apiPort, $webPort, $pgPort, $smtpPort) { if (Port-Open $p) { Write-Host "Port $p is already in use. Close what uses it (or run scripts\dev_stop.ps1) and try again." -ForegroundColor Red; exit 1 } }
$pids = @()

# 1. PostgreSQL (created once, kept afterwards)
$fresh = -not (Test-Path (Join-Path $pgData 'PG_VERSION'))
if ($fresh) {
  Write-Host 'Creating the local database cluster (first run only)...'
  & "$pgBin\initdb.exe" -D $pgData -U postgres --auth=trust -E UTF8 --locale=C *> $null
  if ($LASTEXITCODE -ne 0) { Write-Host 'initdb failed' -ForegroundColor Red; exit 1 }
}
$pg = Start-Process -FilePath "$pgBin\postgres.exe" -ArgumentList @('-D', "`"$pgData`"", '-p', "$pgPort", '-c', 'listen_addresses=127.0.0.1') `
  -RedirectStandardError (Join-Path $dev 'pg.log') -RedirectStandardOutput (Join-Path $dev 'pg.out') -WindowStyle Hidden -PassThru
$pids += $pg.Id
if (-not (Wait-Port $pgPort)) { Write-Host "PostgreSQL did not start. See $dev\pg.log" -ForegroundColor Red; exit 1 }
Start-Sleep -Seconds 1
if ($fresh) { & "$pgBin\createdb.exe" -h 127.0.0.1 -p $pgPort -U postgres trustngo }

# 2. build the API
Write-Host 'Building the API...'
Push-Location (Join-Path $root 'backend')
& go build -o (Join-Path $dev 'api.exe') ./cmd/api
$built = $LASTEXITCODE -eq 0
Pop-Location
if (-not $built) { Write-Host 'go build failed' -ForegroundColor Red; Set-Content $pidFile ($pids -join "`n"); & "$PSScriptRoot\dev_stop.ps1"; exit 1 }

# 3. mail catcher
$mailFile = Join-Path $dev 'mail.txt'
$sink = Start-Process -FilePath 'python' -ArgumentList @("`"$PSScriptRoot\smtp_sink.py`"", "$smtpPort", "`"$mailFile`"") -WindowStyle Hidden -PassThru `
  -RedirectStandardError (Join-Path $dev 'sink.err') -RedirectStandardOutput (Join-Path $dev 'sink.out')
$pids += $sink.Id

# 4. API
$env:DATABASE_URL = "postgres://postgres@127.0.0.1:$pgPort/trustngo?sslmode=disable"
$env:AUTO_MIGRATE = 'true'
$env:APP_ENV = 'development'
$env:PORT = "$apiPort"
$env:CORS_ALLOWED_ORIGINS = "http://localhost:$webPort"
$env:FRONTEND_URL = "http://localhost:$webPort"
$env:JWT_SECRET = 'local-dev-secret-local-dev-secret-0123456789'
$env:BCRYPT_COST = '10'
$env:AUTH_RATE_LIMIT_PER_MIN = '600'
$env:UPLOAD_DIR = Join-Path $dev 'uploads'
$env:SEED_ADMIN_EMAIL = 'admin@demo.test'
$env:SEED_ADMIN_PASSWORD = 'Admin-Demo-Passw0rd1'
$env:PAYMENT_PROVIDER = 'mock'
$env:MOCK_PAYMENT_SECRET = 'local-dev-mock-payment-secret'
$env:SMTP_HOST = '127.0.0.1'
$env:SMTP_PORT = "$smtpPort"
$env:EMAIL_WORKER_INTERVAL = '2s'
$api = Start-Process -FilePath (Join-Path $dev 'api.exe') -WindowStyle Hidden -PassThru `
  -RedirectStandardOutput (Join-Path $dev 'api.out') -RedirectStandardError (Join-Path $dev 'api.err')
$pids += $api.Id
Set-Content $pidFile ($pids -join "`n")
if (-not (Wait-Port $apiPort)) { Write-Host "The API did not start. See $dev\api.err and api.out" -ForegroundColor Red; exit 1 }

# 5. web app
$env:VITE_PROXY_TARGET = $apiBase
$web = Start-Process -FilePath 'node' -ArgumentList @('node_modules/vite/bin/vite.js', '--port', "$webPort", '--strictPort', '--host', 'localhost') `
  -WorkingDirectory (Join-Path $root 'frontend') -WindowStyle Hidden -PassThru `
  -RedirectStandardOutput (Join-Path $dev 'web.out') -RedirectStandardError (Join-Path $dev 'web.err')
$pids += $web.Id
Set-Content $pidFile ($pids -join "`n")
if (-not (Wait-Port $webPort)) { Write-Host "The web app did not start. See $dev\web.err" -ForegroundColor Red; exit 1 }

# 6. optional demo data
function Api([string]$method, [string]$path, $body = $null, [string]$token = '') {
  $h = @{}; if ($token) { $h.Authorization = "Bearer $token" }
  try {
    if ($null -ne $body) { return Invoke-RestMethod -Method $method -Uri "$apiBase/api/v1$path" -Headers $h -ContentType 'application/json' -Body ($body | ConvertTo-Json -Depth 6) }
    return Invoke-RestMethod -Method $method -Uri "$apiBase/api/v1$path" -Headers $h
  } catch { return $null }
}
if ($Seed) {
  Write-Host 'Creating demo data...'
  $pw = 'Demo-Passw0rd1'
  $ngo = Api 'POST' '/auth/register' @{ name = 'Ravi (NGO admin)'; email = 'ngo@demo.test'; password = $pw; role = 'ngo_admin' }
  if (-not $ngo) { $ngo = Api 'POST' '/auth/login' @{ email = 'ngo@demo.test'; password = $pw } }
  Api 'POST' '/auth/register' @{ name = 'Asha (donor)'; email = 'donor@demo.test'; password = $pw; role = 'donor' } | Out-Null
  $admin = Api 'POST' '/auth/login' @{ email = 'admin@demo.test'; password = 'Admin-Demo-Passw0rd1' }
  $tok = $ngo.data.access_token
  $mine = Api 'GET' '/me/ngo' $null $tok
  if (-not $mine) {
    $mine = Api 'POST' '/ngos' @{ name = 'Helping Hands Trust'; registration_no = 'REG-DEMO-001'; city = 'Pune'; state = 'Maharashtra'; description = 'We run free eye-screening camps in rural Maharashtra.' } $tok
    if ($mine) { Api 'POST' "/admin/ngos/$($mine.data.id)/approve" $null $admin.data.access_token | Out-Null }
  }
  $camps = Api 'GET' '/me/campaigns' $null $tok
  if (-not $camps -or $camps.data.Count -eq 0) {
    $cat = (Api 'GET' '/categories').data | Where-Object { $_.slug -eq 'eye-care' } | Select-Object -First 1
    $c = Api 'POST' '/campaigns' @{ title = 'Eye camp for 500 villagers'; description = 'Free eye screening and spectacles for 500 people in five villages.'; category_id = $cat.id; target_amount = '100000.00'; min_donation = '100'; end_date = (Get-Date).AddDays(60).ToString('yyyy-MM-dd'); tiers = @(@{ label = 'Screening'; amount = '500'; impact_text = 'Screens one person' }, @{ label = 'Spectacles'; amount = '1500'; impact_text = 'Gives one pair of glasses' }, @{ label = 'Surgery'; amount = '5000'; impact_text = 'Pays for one cataract operation' }) } $tok
    if ($c) { Api 'POST' "/campaigns/$($c.data.id)/publish" $null $tok | Out-Null }
  }
}

if ($Seed) { & "$PSScriptRoot\seed_demo.ps1" -ApiBase $apiBase -PgPort $pgPort }

Write-Host ''
Write-Host 'Everything is running.' -ForegroundColor Green
Write-Host "  Web app        http://localhost:$webPort"
Write-Host "  API health     http://localhost:$apiPort/healthz"
Write-Host "  Emails         $mailFile   (open it to read the receipt emails)"
Write-Host "  Logs           $dev\api.out  (API),  $dev\web.err  (web)"
Write-Host ''
Write-Host 'Accounts (password in brackets):'
Write-Host '  platform admin   admin@demo.test   (Admin-Demo-Passw0rd1)'
if ($Seed) { Write-Host '  NGO admin        ngo@demo.test     (Demo-Passw0rd1)'; Write-Host '  donor            donor@demo.test   (Demo-Passw0rd1)' }
else { Write-Host '  (run with -Seed to also get a demo NGO, campaign and donor)' }
Write-Host ''
Write-Host 'Stop everything with:  powershell -File scripts\dev_stop.ps1'
