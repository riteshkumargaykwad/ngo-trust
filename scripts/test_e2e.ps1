# End-to-end manual-test harness for Phase 2 (AC2.1 without Docker, AC2.8).
# Starts: throwaway PostgreSQL -> real API binary (auto-migrates) -> Vite dev server (proxy),
# then probes the full chain like a browser would. Stops everything at the end.
$ErrorActionPreference = 'Continue'
. "$PSScriptRoot\pg_temp.ps1"
$root     = Split-Path $PSScriptRoot -Parent
$api      = Join-Path $root '.tmp\api.exe'
$apiPort  = 18080
$webPort  = 5191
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
# $body: a hashtable/object (sent as JSON) or a ready HttpContent (multipart uploads).
function Http([string]$method, [string]$url, [hashtable]$headers = @{}, $body = $null) {
  $req = New-Object System.Net.Http.HttpRequestMessage ([System.Net.Http.HttpMethod]::new($method), $url)
  foreach ($k in $headers.Keys) { [void]$req.Headers.TryAddWithoutValidation($k, [string]$headers[$k]) }
  if ($body -is [System.Net.Http.HttpContent]) { $req.Content = $body }
  elseif ($null -ne $body) { $req.Content = New-Object System.Net.Http.StringContent (($body | ConvertTo-Json -Depth 6 -Compress), [System.Text.Encoding]::UTF8, 'application/json') }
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

function Auth([string]$token) { if ($token) { return @{ Authorization = "Bearer $token" } } else { return @{} } }

function Json($r) { try { return ($r.Body | ConvertFrom-Json) } catch { return $null } }

# multipart upload of one in-memory file part named "file"
function Upload([string]$url, [string]$token, [hashtable]$fields, [string]$fileName, [byte[]]$bytes) {
  $form = New-Object System.Net.Http.MultipartFormDataContent
  foreach ($k in $fields.Keys) { $form.Add((New-Object System.Net.Http.StringContent ([string]$fields[$k])), $k) }
  $part = New-Object System.Net.Http.ByteArrayContent (, $bytes)
  $form.Add($part, 'file', $fileName)
  return Http 'POST' $url (Auth $token) $form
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
  $env:JWT_SECRET = 'e2e-secret-e2e-secret-e2e-secret-e2e-secret'
  $env:BCRYPT_COST = '6'
  $env:AUTH_RATE_LIMIT_PER_MIN = '1000'
  $env:UPLOAD_DIR = "$root\.tmp\uploads"
  $env:SEED_ADMIN_EMAIL = 'admin-e2e@trust-ngo.test'
  $env:SEED_ADMIN_PASSWORD = 'Adm1n-E2E-Passw0rd'
  $env:PAYMENT_PROVIDER = 'mock'
  $env:MOCK_PAYMENT_SECRET = 'e2e-mock-payment-secret'
  $env:SMTP_HOST = '127.0.0.1'
  $env:SMTP_PORT = '11026'
  $env:EMAIL_WORKER_INTERVAL = '1s'
  $env:FRONTEND_URL = "http://localhost:$webPort"
  $mailFile = "$root\.tmp\mail.txt"
  Remove-Item $mailFile -ErrorAction SilentlyContinue
  $sink = Start-Process -FilePath 'python' -ArgumentList @("`"$PSScriptRoot\smtp_sink.py`"", '11026', "`"$mailFile`"") -PassThru -WindowStyle Hidden -RedirectStandardError "$root\.tmp\sink.err"
  $script:procs += $sink
  Start-Sleep -Milliseconds 800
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

  Write-Host '--- Phase 3: register -> NGO -> documents -> admin approval -> campaign -> search'
  $api1 = "$apiBase/api/v1"
  $uniq = ([guid]::NewGuid().ToString('N')).Substring(0, 8)
  $pw = 'Passw0rd-E2E'
  $ngoEmail = "ngo-$uniq@trust-ngo.test"

  $r = Http 'POST' "$api1/auth/register" @{} @{ name = 'E2E NGO'; email = $ngoEmail; password = 'weak'; role = 'ngo_admin' }
  Step 'register with a weak password -> 422 with field errors' (($r.Status -eq 422) -and ($r.Body -match '"field":"password"')) "status=$($r.Status)"
  $r = Http 'POST' "$api1/auth/register" @{} @{ name = 'E2E NGO'; email = $ngoEmail; password = $pw; role = 'ngo_admin' }
  Step 'register an NGO admin -> 201 with tokens' (($r.Status -eq 201) -and (Json $r).data.access_token) "status=$($r.Status) $($r.Body)"
  $ngoToken = (Json $r).data.access_token
  $ngoRefresh = (Json $r).data.refresh_token
  $r = Http 'POST' "$api1/auth/register" @{} @{ name = 'E2E NGO'; email = $ngoEmail.ToUpper(); password = $pw; role = 'ngo_admin' }
  Step 'duplicate email (any case) -> 409' ($r.Status -eq 409)

  $hash = (& "$script:PgBin\psql.exe" -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -At -X -c "select password_hash from users where email='$ngoEmail'").Trim()
  Step 'password is stored as a bcrypt hash only' (($hash -match '^\$2[aby]\$06\$') -and ($hash -notmatch [regex]::Escape($pw)))

  $r = Http 'POST' "$api1/auth/login" @{} @{ email = $ngoEmail; password = 'Wrong-Passw0rd' }
  $r2 = Http 'POST' "$api1/auth/login" @{} @{ email = "nobody-$uniq@trust-ngo.test"; password = 'Wrong-Passw0rd' }
  Step 'wrong password and unknown email give the same 401' (($r.Status -eq 401) -and ($r2.Status -eq 401) -and ($r.Body -eq $r2.Body))

  $r = Http 'GET' "$api1/me"
  Step 'GET /me without a token -> 401' ($r.Status -eq 401)
  $r = Http 'GET' "$api1/me" (Auth 'garbage.token.value')
  Step 'GET /me with a bad token -> 401' ($r.Status -eq 401)
  $r = Http 'GET' "$api1/admin/ngos" (Auth $ngoToken)
  Step 'an NGO admin cannot open the admin queue -> 403' ($r.Status -eq 403)

  $r = Http 'POST' "$api1/ngos" (Auth $ngoToken) @{ name = "E2E NGO $uniq"; registration_no = "REG-$uniq"; city = 'Pune' }
  Step 'create the NGO -> 201 pending' (($r.Status -eq 201) -and ((Json $r).data.status -eq 'pending')) "status=$($r.Status) $($r.Body)"
  $ngoId = (Json $r).data.id

  $cats = (Json (Http 'GET' "$api1/categories")).data
  $catId = $cats[0].id
  $campaign = @{ title = "E2E eye camp $uniq"; description = 'Free eye screening for 500 people in rural Maharashtra.'; category_id = $catId; target_amount = '100000.00'; min_donation = '100'; end_date = (Get-Date).AddDays(30).ToString('yyyy-MM-dd'); tiers = @(@{ label = 'Screening'; amount = '500'; impact_text = 'Screens one person' }) }
  $r = Http 'POST' "$api1/campaigns" (Auth $ngoToken) $campaign
  Step 'an unverified NGO cannot create a campaign -> 403' ($r.Status -eq 403)

  $pdf = [System.Text.Encoding]::ASCII.GetBytes("%PDF-1.4`n1 0 obj`n<< /Type /Catalog >>`nendobj`n%%EOF`n")
  $r = Upload "$api1/ngos/$ngoId/documents" $ngoToken @{ doc_type = 'registration_certificate' } 'certificate.pdf' $pdf
  Step 'upload a PDF document -> 201' (($r.Status -eq 201) -and ((Json $r).data.mime -eq 'application/pdf')) "status=$($r.Status) $($r.Body)"
  $docId = (Json $r).data.id
  $sha = (Json $r).data.sha256
  $expected = ([System.BitConverter]::ToString([System.Security.Cryptography.SHA256]::Create().ComputeHash($pdf)) -replace '-', '').ToLower()
  Step 'the stored SHA-256 matches the file' ($sha -eq $expected)

  $exe = [byte[]](0x4D, 0x5A, 0x90, 0x00) + (New-Object byte[] 200)
  $r = Upload "$api1/ngos/$ngoId/documents" $ngoToken @{ doc_type = 'other' } 'innocent.pdf' $exe
  Step 'an .exe renamed to .pdf is refused -> 415' ($r.Status -eq 415) "status=$($r.Status)"
  $big = [byte[]](0x25, 0x50, 0x44, 0x46, 0x2D) + (New-Object byte[] (10 * 1024 * 1024 + 10))
  $r = Upload "$api1/ngos/$ngoId/documents" $ngoToken @{ doc_type = 'other' } 'big.pdf' $big
  Step 'a file over 10 MB is refused -> 413' ($r.Status -eq 413) "status=$($r.Status)"

  $r = Http 'GET' "$api1/documents/$docId/file" (Auth $ngoToken)
  Step 'the owner can download the document back (same bytes)' (($r.Status -eq 200) -and ($r.Headers['content-type'] -eq 'application/pdf') -and ($r.Body -match '^%PDF-1.4'))
  $r = Http 'GET' "$api1/documents/$docId/file"
  Step 'the document is not public -> 401' ($r.Status -eq 401)

  $r = Http 'POST' "$api1/auth/login" @{} @{ email = 'admin-e2e@trust-ngo.test'; password = 'Adm1n-E2E-Passw0rd' }
  Step 'the seeded platform admin can log in' (($r.Status -eq 200) -and ((Json $r).data.user.role -eq 'platform_admin')) "status=$($r.Status) $($r.Body)"
  $adminToken = (Json $r).data.access_token

  $r = Http 'GET' "$api1/admin/ngos?status=pending&limit=50" (Auth $adminToken)
  $queued = @((Json $r).data | Where-Object { $_.id -eq $ngoId })
  Step 'the pending NGO is in the admin queue with its document' (($r.Status -eq 200) -and ($queued.Count -eq 1) -and ($queued[0].documents.Count -eq 1))

  $r = Http 'POST' "$api1/admin/ngos/$ngoId/reject" (Auth $adminToken) @{}
  Step 'rejecting without a reason -> 422' (($r.Status -eq 422) -and ($r.Body -match '"field":"reason"'))
  $r = Http 'POST' "$api1/admin/ngos/$ngoId/approve" (Auth $adminToken)
  Step 'approve the NGO -> verified' (($r.Status -eq 200) -and ((Json $r).data.status -eq 'verified')) "status=$($r.Status) $($r.Body)"

  $r = Http 'POST' "$api1/campaigns" (Auth $ngoToken) $campaign
  Step 'a verified NGO creates a campaign -> 201 draft' (($r.Status -eq 201) -and ((Json $r).data.status -eq 'draft')) "status=$($r.Status) $($r.Body)"
  $campaignId = (Json $r).data.id
  $r = Http 'GET' "$api1/campaigns/$campaignId"
  Step 'a draft is hidden from the public -> 404' ($r.Status -eq 404)
  $r = Http 'GET' "$api1/campaigns/$campaignId" (Auth $ngoToken)
  Step 'the owner can see their draft' ($r.Status -eq 200)

  $r = Http 'POST' "$api1/campaigns/$campaignId/publish" (Auth $ngoToken)
  Step 'publish the campaign -> active' (($r.Status -eq 200) -and ((Json $r).data.status -eq 'active')) "status=$($r.Status) $($r.Body)"

  $q = "E2E%20eye%20camp%20$uniq"
  $r = Http 'GET' "$api1/campaigns?q=$q"
  $list = Json $r
  Step 'the campaign appears in the public search' (($r.Status -eq 200) -and ($list.meta.total -eq 1) -and ($list.data[0].id -eq $campaignId))
  Step 'the list item shows NGO badge, progress and days left' (($list.data[0].ngo.verified -eq $true) -and ($list.data[0].progress_percent -eq 0) -and ($list.data[0].days_left -ge 29) -and ($list.data[0].target_amount -eq '100000.00'))
  $r = Http 'GET' "$api1/campaigns?q=nothing-matches-$uniq"
  Step 'a search with no match returns an empty list' (($r.Status -eq 200) -and ($r.Body -match '"data":\[\]'))

  $r = Http 'POST' "$api1/auth/refresh" @{} @{ refresh_token = $ngoRefresh }
  Step 'refresh rotates the token' (($r.Status -eq 200) -and ((Json $r).data.refresh_token -ne $ngoRefresh))
  $r = Http 'POST' "$api1/auth/refresh" @{} @{ refresh_token = $ngoRefresh }
  Step 'reusing the old refresh token is refused -> 401' ($r.Status -eq 401)

  Write-Host '--- Phase 3 through the Vite proxy (what the browser uses)'
  $r = Http 'GET' "$webBase/api/v1/campaigns?q=$q"
  Step 'campaign search through the proxy' (($r.Status -eq 200) -and ((Json $r).meta.total -eq 1))
  $r = Http 'GET' "$webBase/api/v1/me"
  Step 'protected endpoint through the proxy -> 401 without a token' ($r.Status -eq 401)
  foreach ($route in '/login', '/register', "/campaigns/$campaignId", '/ngo', '/admin/ngos') {
    $r = Http 'GET' "$webBase$route"
    Step "SPA route $route serves the app shell" (($r.Status -eq 200) -and ($r.Body -match 'id="root"'))
  }
  foreach ($file in 'views/pages/auth/LoginPage.jsx', 'views/pages/public/HomePage.jsx', 'views/pages/ngo/CampaignFormPage.jsx', 'views/pages/admin/NgoReviewPage.jsx') {
    $r = Http 'GET' "$webBase/src/$file"
    Step "page module compiles: $file" ($r.Status -eq 200)
  }

  Write-Host '--- Phase 4: donate -> verify -> receipt -> webhook -> email -> refund'
  function HmacHex([string]$secret, [string]$data) {
    $h = New-Object System.Security.Cryptography.HMACSHA256 (, [System.Text.Encoding]::UTF8.GetBytes($secret))
    return ([System.BitConverter]::ToString($h.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($data))) -replace '-', '').ToLower()
  }
  function Psql([string]$sql) { return (& "$script:PgBin\psql.exe" -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -At -X -c $sql).Trim() }
  function Raised() { return (Json (Http 'GET' "$api1/campaigns/$campaignId")).data.raised_amount }

  $donorEmail = "donor-$uniq@trust-ngo.test"
  $r = Http 'POST' "$api1/auth/register" @{} @{ name = 'E2E Donor'; email = $donorEmail; password = $pw; role = 'donor' }
  Step 'register a donor -> 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body)"
  $donorToken = (Json $r).data.access_token

  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" @{} @{ amount = '500' }
  Step 'donating without signing in -> 401' ($r.Status -eq 401)
  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" (Auth $ngoToken) @{ amount = '500' }
  Step 'an NGO admin cannot donate -> 403' ($r.Status -eq 403)
  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" (Auth $donorToken) @{ amount = '99' }
  Step 'below the minimum -> 422 on amount' (($r.Status -eq 422) -and ($r.Body -match '"field":"amount"'))
  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" (Auth $donorToken) @{ amount = '1000001' }
  Step 'above the maximum -> 422 on amount' (($r.Status -eq 422) -and ($r.Body -match '"field":"amount"'))

  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" (Auth $donorToken) @{ amount = '750'; is_anonymous = $true }
  Step 'donate 750 -> 201 initiated with a checkout order' (($r.Status -eq 201) -and ((Json $r).data.status -eq 'initiated') -and ((Json $r).data.checkout.order_id -match '^order_mock_')) "status=$($r.Status) $($r.Body)"
  $d1 = (Json $r).data.id
  $o1 = (Json $r).data.checkout.order_id
  Step 'an unpaid donation raises nothing' ((Raised) -eq '0.00')

  $r = Http 'POST' "$api1/payments/verify" (Auth $donorToken) @{ donation_id = $d1; order_id = $o1; payment_id = 'pay_forged'; signature = ('a' * 64) }
  Step 'a forged signature is refused -> 400' ($r.Status -eq 400)
  Step 'after the forged call the donation is still initiated and nothing was raised' (((Json (Http 'GET' "$api1/donations/$d1" (Auth $donorToken))).data.status -eq 'initiated') -and ((Raised) -eq '0.00'))

  $r = Http 'POST' "$api1/payments/mock/pay" (Auth $donorToken) @{ donation_id = $d1; outcome = 'success' }
  Step 'test checkout returns a payment id and signature' (($r.Status -eq 200) -and ((Json $r).data.signature.Length -eq 64)) $r.Body
  $pay1 = (Json $r).data.payment_id
  $sig1 = (Json $r).data.signature
  $r = Http 'POST' "$api1/payments/verify" (Auth $donorToken) @{ donation_id = $d1; order_id = $o1; payment_id = $pay1; signature = $sig1 }
  $v = Json $r
  Step 'verify with the real signature -> success with receipt number' (($r.Status -eq 200) -and ($v.data.status -eq 'success') -and ($v.data.receipt_no -match '^TN-\d{4}-\d{6}$')) "status=$($r.Status) $($r.Body)"
  $receipt1 = $v.data.receipt_no
  Step 'the campaign now shows 750.00 raised (public page)' ((Raised) -eq '750.00')
  $r = Http 'POST' "$api1/payments/verify" (Auth $donorToken) @{ donation_id = $d1; order_id = $o1; payment_id = $pay1; signature = $sig1 }
  Step 'verifying twice is harmless and counts once' (($r.Status -eq 200) -and ((Raised) -eq '750.00'))

  $r = Http 'GET' "$api1/donations/$d1/receipt" (Auth $donorToken)
  Step 'receipt is a PDF with the receipt number' (($r.Status -eq 200) -and ($r.Headers['content-type'] -eq 'application/pdf') -and ($r.Body -match '^%PDF-') -and ($r.Body -match [regex]::Escape($receipt1)) -and ($r.Body -match 'INR 750.00'))
  $r = Http 'GET' "$api1/donations/$d1/receipt" (Auth $ngoToken)
  Step 'an NGO admin cannot fetch the receipt -> 403' ($r.Status -eq 403)

  # webhook: second donation paid by a signed gateway notification, delivered three times
  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" (Auth $donorToken) @{ tier_id = $null; amount = '250.50' }
  $d2 = (Json $r).data.id
  $o2 = (Json $r).data.checkout.order_id
  $body = "{`"event`":`"payment.captured`",`"order_id`":`"$o2`",`"payment_id`":`"pay_hook_e2e`"}"
  $good = HmacHex 'e2e-mock-payment-secret' $body
  function Hook([string]$payload, [string]$sig) {
    $c = New-Object System.Net.Http.StringContent ($payload, [System.Text.Encoding]::UTF8, 'application/json')
    return Http 'POST' "$api1/payments/webhook" @{ 'X-Razorpay-Signature' = $sig } $c
  }
  $r = Hook $body (HmacHex 'wrong-secret' $body)
  Step 'webhook with a wrong signature -> 400' ($r.Status -eq 400)
  Step 'a rejected webhook changed nothing' ((Raised) -eq '750.00')
  1..3 | ForEach-Object { $script:lastHook = Hook $body $good }
  Step 'signed webhook delivered 3 times -> 200 each' ($script:lastHook.Status -eq 200)
  Step 'the donation is success and the total moved once (750.00 + 250.50)' (((Json (Http 'GET' "$api1/donations/$d2" (Auth $donorToken))).data.status -eq 'success') -and ((Raised) -eq '1000.50'))

  $mine = Json (Http 'GET' "$api1/me/donations?limit=1&page=1" (Auth $donorToken))
  Step 'my donations lists both, paged' (($mine.meta.total -eq 2) -and ($mine.data.Count -eq 1))
  $r = Http 'GET' "$api1/me/donations" (Auth $ngoToken)
  Step 'my donations is for donors only -> 403' ($r.Status -eq 403)

  # database consistency (AC4.1, AC4.6)
  $sumDon = Psql "select coalesce(sum(amount),0) from donations where campaign_id='$campaignId' and status='success'"
  $sumAlloc = Psql "select coalesce(sum(amount),0) from allocations where campaign_id='$campaignId' and status='reserved'"
  $raisedDb = Psql "select raised_amount from campaigns where id='$campaignId'"
  Step "raised_amount ($raisedDb) = sum of successful donations ($sumDon) = sum of allocations ($sumAlloc)" (([decimal]$raisedDb -eq [decimal]$sumDon) -and ([decimal]$sumDon -eq [decimal]$sumAlloc) -and ([decimal]$raisedDb -eq 1000.50))
  Step 'two audit rows donation.success' ((Psql "select count(*) from audit_logs where action='donation.success' and entity_id in ('$d1','$d2')") -eq '2')

  # monthly gift
  $r = Http 'POST' "$api1/subscriptions" (Auth $donorToken) @{ campaign_id = $campaignId; amount = '300' }
  Step 'start a monthly gift -> 201 with its first payment' (($r.Status -eq 201) -and ((Json $r).data.subscription.status -eq 'active') -and ((Json $r).data.donation.type -eq 'recurring')) $r.Body
  $subId = (Json $r).data.subscription.id
  $r = Http 'POST' "$api1/subscriptions/$subId/cancel" (Auth $donorToken)
  Step 'cancel the monthly gift' (($r.Status -eq 200) -and ((Json $r).data.status -eq 'cancelled'))

  # emails are really sent through SMTP by the background worker
  $mailOk = $false
  for ($i = 0; $i -lt 20; $i++) {
    if (Test-Path $mailFile) {
      $mail = Get-Content $mailFile -Raw
      if (($mail -match [regex]::Escape($receipt1)) -and ($mail -match 'is now a verified NGO' -or $mail -match 'verified=?20NGO|verified NGO')) { $mailOk = $true; break }
    }
    Start-Sleep -Milliseconds 500
  }
  Step 'the receipt email and the NGO-approved email arrived at the SMTP server' $mailOk
  $mail = Get-Content $mailFile -Raw
  Step 'receipt mail has the donor address, amount and a multipart body' (($mail -match [regex]::Escape($donorEmail)) -and ($mail -match 'multipart/alternative') -and ($mail -match '750.00'))
  Step 'sent rows are marked sent in the outbox' ([int](Psql "select count(*) from email_outbox where status='sent'") -ge 2)

  # refund
  $r = Http 'POST' "$api1/admin/donations/$d1/refund" (Auth $donorToken) @{ reason = 'no' }
  Step 'a donor cannot refund -> 403' ($r.Status -eq 403)
  $r = Http 'POST' "$api1/admin/donations/$d1/refund" (Auth $adminToken) @{ reason = '' }
  Step 'refund without a reason -> 422' ($r.Status -eq 422)
  $r = Http 'POST' "$api1/admin/donations/$d1/refund" (Auth $adminToken) @{ reason = 'Donor requested a refund' }
  Step 'admin refunds the first donation -> refunded, allocations reversed' (($r.Status -eq 200) -and ((Json $r).data.status -eq 'refunded') -and ((Json $r).data.allocations[0].status -eq 'reversed')) $r.Body
  Step 'raised amount went down by the refund (250.50 left)' ((Raised) -eq '250.50')
  $r = Http 'POST' "$api1/admin/donations/$d1/refund" (Auth $adminToken) @{ reason = 'again' }
  Step 'refunding twice -> 409' ($r.Status -eq 409)
  Step 'the refund is in the audit trail' ((Psql "select count(*) from audit_logs where action='donation.refund' and entity_id='$d1'") -eq '1')

  # a closed campaign refuses donations
  Psql "update campaigns set status='closed', closed_at=now() where id='$campaignId'" | Out-Null
  $r = Http 'POST' "$api1/campaigns/$campaignId/donate" (Auth $donorToken) @{ amount = '500' }
  Step 'donating to a closed campaign -> 409' ($r.Status -eq 409)
  Psql "update campaigns set status='active', closed_at=null where id='$campaignId'" | Out-Null

  Write-Host '--- Phase 4 through the Vite proxy'
  $r = Http 'GET' "$webBase/api/v1/campaigns/$campaignId"
  Step 'campaign page data through the proxy shows the new total' ((Json $r).data.raised_amount -eq '250.50')
  foreach ($route in '/donations', "/pay/$d2") {
    $r = Http 'GET' "$webBase$route"
    Step "SPA route $route serves the app shell" (($r.Status -eq 200) -and ($r.Body -match 'id="root"'))
  }
  foreach ($file in 'views/components/campaign/DonateWidget.jsx', 'views/components/donation/CheckoutDialog.jsx', 'views/pages/donor/MyDonationsPage.jsx', 'views/pages/donor/PayPage.jsx') {
    $r = Http 'GET' "$webBase/src/$file"
    Step "page module compiles: $file" ($r.Status -eq 200)
  }
  Write-Host '--- dashboards and admin lists'
  $r = Http 'GET' "$api1/stats"
  Step 'public stats need no sign-in and show the numbers' (($r.Status -eq 200) -and ((Json $r).data.active_campaigns -ge 1) -and ((Json $r).data.verified_ngos -ge 1)) $r.Body
  $r = Http 'GET' "$api1/me/dashboard" (Auth $donorToken)
  $dd = (Json $r).data
  Step 'donor dashboard: total donated 250.50, one donation, 6 monthly points' (($r.Status -eq 200) -and ($dd.stats.total_donated -eq '250.50') -and ($dd.stats.donation_count -eq 1) -and ($dd.monthly.Count -eq 6)) $r.Body
  Step 'donor dashboard is for donors only (NGO admin -> 403)' ((Http 'GET' "$api1/me/dashboard" (Auth $ngoToken)).Status -eq 403)
  $r = Http 'GET' "$api1/me/ngo/dashboard" (Auth $ngoToken)
  $nd = (Json $r).data
  Step 'NGO dashboard: raised 250.50, 30 daily points, supporters link to the campaign' (($r.Status -eq 200) -and ($nd.stats.total_raised -eq '250.50') -and ($nd.daily.Count -eq 30) -and ($nd.recent[0].campaign_id -eq $campaignId)) $r.Body
  $r = Http 'GET' "$api1/admin/dashboard" (Auth $adminToken)
  $ad = (Json $r).data
  Step 'admin dashboard: 30 daily points, activity feed, recent donations with donor identity' (($r.Status -eq 200) -and ($ad.daily.Count -eq 30) -and ($ad.activity.Count -ge 1) -and ($ad.recent_donations[0].donor.email)) $r.Body
  Step 'admin dashboard counts the refund' ([decimal]$ad.stats.total_refunded -ge 750)
  Step 'admin dashboard is for admins only (donor -> 403)' ((Http 'GET' "$api1/admin/dashboard" (Auth $donorToken)).Status -eq 403)
  $r = Http 'GET' "$api1/admin/donations?status=refunded" (Auth $adminToken)
  Step 'admin donation list filters by status' (($r.Status -eq 200) -and ((Json $r).data.Count -ge 1) -and ((Json $r).data[0].status -eq 'refunded'))
  Step 'admin donation list rejects an unknown status -> 422' ((Http 'GET' "$api1/admin/donations?status=nope" (Auth $adminToken)).Status -eq 422)
  $r = Http 'GET' "$api1/admin/campaigns?q=E2E%20eye%20camp%20$uniq" (Auth $adminToken)
  Step 'admin campaign list finds the campaign' (($r.Status -eq 200) -and ((Json $r).meta.total -eq 1))
  foreach ($route in '/donor', '/admin', '/admin/campaigns', '/admin/donations') {
    $r = Http 'GET' "$webBase$route"
    Step "SPA route $route serves the app shell" (($r.Status -eq 200) -and ($r.Body -match 'id="root"'))
  }
  foreach ($file in 'views/pages/donor/DonorDashboardPage.jsx', 'views/pages/admin/AdminDashboardPage.jsx', 'views/pages/admin/AdminDonationsPage.jsx', 'views/components/charts/DonationsLine.jsx') {
    $r = Http 'GET' "$webBase/src/$file"
    Step "page module compiles: $file" ($r.Status -eq 200)
  }
  $r = Http 'GET' "$webBase/images/hero-volunteers.jpg"
  Step 'hero photo is served' (($r.Status -eq 200) -and ($r.Headers['content-type'] -match 'image/jpeg'))
  Write-Host '--- audit trail and logs'
  $audit = (& "$script:PgBin\psql.exe" -h 127.0.0.1 -p $script:PgPort -U postgres -d trustngo -At -X -c "select string_agg(distinct action, ',' order by action) from audit_logs where entity_id in ('$ngoId','$campaignId')").Trim()
  Step "audit rows exist for the flow ($audit)" (($audit -match 'ngo.approve') -and ($audit -match 'ngo.create') -and ($audit -match 'campaign.publish') -and ($audit -match 'ngo.document_upload'))
  $log = Get-Content "$root\.tmp\api.out" -Raw
  Step 'passwords and tokens never appear in the API log' (($log -notmatch [regex]::Escape($pw)) -and ($log -notmatch 'Adm1n-E2E') -and ($log -notmatch [regex]::Escape($ngoToken)) -and ($log -notmatch [regex]::Escape($adminToken)))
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
