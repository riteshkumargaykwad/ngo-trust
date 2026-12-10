# Fills a running local instance with realistic demo data: 8 verified NGOs with 2 campaigns each (one
# per category pair, with photos), pending and rejected NGOs for the admin queue, 12 donors and a few
# hundred real donations made through the API (mock gateway), including failed, unpaid and refunded ones.
# Safe to run again: existing accounts, NGOs and campaigns are reused and funded campaigns are skipped.
#   powershell -File scripts/seed_demo.ps1 [-ApiBase http://127.0.0.1:8081] [-PgPort 55433]
param(
  [string]$ApiBase = 'http://127.0.0.1:8081',
  [int]$PgPort = 55433,
  [string]$AdminEmail = 'admin@demo.test',
  [string]$AdminPassword = 'Admin-Demo-Passw0rd1'
)
$ErrorActionPreference = 'Continue'
$root = Split-Path $PSScriptRoot -Parent
$api = "$ApiBase/api/v1"
$data = Get-Content (Join-Path $root 'demo\demo-data.json') -Raw -Encoding UTF8 | ConvertFrom-Json
$pw = $data.password
$images = Join-Path $root 'demo\images'
$psql = 'C:\Program Files\PostgreSQL\18\bin\psql.exe'
Add-Type -AssemblyName System.Net.Http
$http = New-Object System.Net.Http.HttpClient
$http.Timeout = [TimeSpan]::FromSeconds(60)
$rng = New-Object System.Random 42
$script:made = @{ ngos = 0; campaigns = 0; donations = 0; covers = 0 }

function Send([string]$method, [string]$path, $body = $null, [string]$token = '', $content = $null) {
  $req = New-Object System.Net.Http.HttpRequestMessage ([System.Net.Http.HttpMethod]::new($method)), "$api$path"
  if ($token) { [void]$req.Headers.TryAddWithoutValidation('Authorization', "Bearer $token") }
  if ($content) { $req.Content = $content }
  elseif ($null -ne $body) { $req.Content = New-Object System.Net.Http.StringContent (($body | ConvertTo-Json -Depth 8 -Compress), [System.Text.Encoding]::UTF8, 'application/json') }
  $res = $http.SendAsync($req).GetAwaiter().GetResult()
  $text = $res.Content.ReadAsStringAsync().GetAwaiter().GetResult()
  $json = $null; try { $json = $text | ConvertFrom-Json } catch {}
  return [pscustomobject]@{ Status = [int]$res.StatusCode; Json = $json; Body = $text }
}

function Upload([string]$path, [string]$token, [hashtable]$fields, [string]$fileName, [byte[]]$bytes, [string]$mime) {
  $form = New-Object System.Net.Http.MultipartFormDataContent
  foreach ($k in $fields.Keys) { $form.Add((New-Object System.Net.Http.StringContent ([string]$fields[$k])), $k) }
  $part = New-Object System.Net.Http.ByteArrayContent (, $bytes)
  $part.Headers.ContentType = [System.Net.Http.Headers.MediaTypeHeaderValue]::Parse($mime)
  $form.Add($part, 'file', $fileName)
  return Send 'POST' $path $null $token $form
}

function Login-Or-Register([string]$name, [string]$email, [string]$role) {
  $r = Send 'POST' '/auth/login' @{ email = $email; password = $pw }
  if ($r.Status -ne 200) {
    $r = Send 'POST' '/auth/register' @{ name = $name; email = $email; password = $pw; role = $role }
    if ($r.Status -ne 201) { Write-Host "  ! cannot create $email : $($r.Body)" -ForegroundColor Red; return $null }
  }
  return $r.Json.data.access_token
}

function Psql([string]$sql) { & $psql -h 127.0.0.1 -p $PgPort -U postgres -d trustngo -At -X -c $sql 2>&1 }

$pdf = [System.Text.Encoding]::ASCII.GetBytes("%PDF-1.4`n1 0 obj`n<< /Type /Catalog >>`nendobj`ntrailer`n<< /Root 1 0 R >>`n%%EOF`n")

# ---------------------------------------------------------------- admin and categories
$r = Send 'POST' '/auth/login' @{ email = $AdminEmail; password = $AdminPassword }
if ($r.Status -ne 200) { Write-Host "Cannot log in as the platform admin ($AdminEmail). Is the API running at $ApiBase and started with SEED_ADMIN_*?" -ForegroundColor Red; exit 1 }
$admin = $r.Json.data.access_token
$cats = @{}; foreach ($c in (Send 'GET' '/categories').Json.data) { $cats[$c.slug] = $c.id }

function Ensure-Ngo($n, [string]$token) {
  $mine = Send 'GET' '/me/ngo' $null $token
  if ($mine.Status -eq 200 -and $mine.Json.data) { return $mine.Json.data }
  $c = Send 'POST' '/ngos' @{ name = $n.name; registration_no = $n.registration_no; city = $n.city; state = $n.state; description = $n.description } $token
  if ($c.Status -ne 201) { Write-Host "  ! NGO $($n.name): $($c.Body)" -ForegroundColor Red; return $null }
  $script:made.ngos++
  Upload "/ngos/$($c.Json.data.id)/documents" $token @{ doc_type = 'registration_certificate' } 'registration-certificate.pdf' $pdf 'application/pdf' | Out-Null
  return $c.Json.data
}

# ---------------------------------------------------------------- verified NGOs and campaigns
Write-Host '--- verified NGOs and campaigns'
$campaigns = @()   # every demo campaign: id, goal share, tiers
foreach ($n in $data.ngos) {
  $tok = Login-Or-Register $n.owner $n.email 'ngo_admin'
  if (-not $tok) { continue }
  $ngo = Ensure-Ngo $n $tok
  if (-not $ngo) { continue }
  if ($ngo.status -ne 'verified') { Send 'POST' "/admin/ngos/$($ngo.id)/approve" $null $admin | Out-Null }
  $existing = @((Send 'GET' '/me/campaigns?limit=50' $null $tok).Json.data)
  foreach ($c in $n.campaigns) {
    $have = $existing | Where-Object { $_.title -eq $c.title } | Select-Object -First 1
    if ($have) { $id = $have.id } else {
      $tiers = @(); foreach ($t in $c.tiers) { $tiers += @{ label = $t[0]; amount = $t[1]; impact_text = $t[2] } }
      $body = @{ title = $c.title; description = $c.description; category_id = $cats[$c.category]; target_amount = "$($c.target).00"; min_donation = $c.min
        end_date = (Get-Date).AddDays([int]$c.days).ToString('yyyy-MM-dd'); tiers = $tiers }
      $cr = Send 'POST' '/campaigns' $body $tok
      if ($cr.Status -ne 201) { Write-Host "  ! campaign '$($c.title)': $($cr.Body)" -ForegroundColor Red; continue }
      $id = $cr.Json.data.id
      $script:made.campaigns++
    }
    $view = (Send 'GET' "/campaigns/$id" $null $tok).Json.data
    if (-not $view.cover_url) {
      $bytes = [System.IO.File]::ReadAllBytes((Join-Path $images $c.image))
      $up = Upload "/campaigns/$id/cover" $tok @{} $c.image $bytes 'image/jpeg'
      if ($up.Status -eq 200) { $script:made.covers++ } else { Write-Host "  ! cover for '$($c.title)': $($up.Body)" -ForegroundColor Red }
    }
    if ($view.status -eq 'draft') { Send 'POST' "/campaigns/$id/publish" $null $tok | Out-Null }
    $campaigns += [pscustomobject]@{ Id = $id; Title = $c.title; Target = [decimal]$c.target; Funded = [double]$c.funded; Tiers = @($c.tiers | ForEach-Object { [decimal]$_[1] }) }
    Write-Host ("  {0,-16} {1}" -f $n.key, $c.title)
  }
}

# the campaign created by dev_start -Seed (Helping Hands) gets a photo and some donations too
$hh = Send 'POST' '/auth/login' @{ email = 'ngo@demo.test'; password = $pw }
if ($hh.Status -eq 200) {
  $hhTok = $hh.Json.data.access_token
  foreach ($c in @((Send 'GET' '/me/campaigns?limit=50' $null $hhTok).Json.data)) {
    if ($c.status -ne 'active') { continue }
    if (-not $c.cover_url) { Upload "/campaigns/$($c.id)/cover" $hhTok @{} 'eyecare-village-camp.jpg' ([System.IO.File]::ReadAllBytes((Join-Path $images 'eyecare-village-camp.jpg'))) 'image/jpeg' | Out-Null; $script:made.covers++ }
    $campaigns += [pscustomobject]@{ Id = $c.id; Title = $c.title; Target = [decimal]$c.target_amount; Funded = 0.34; Tiers = @(500, 1500, 5000) }
  }
}

# ---------------------------------------------------------------- pending and rejected NGOs for the admin queue
Write-Host '--- NGOs waiting for review'
foreach ($n in $data.pending_ngos) {
  $tok = Login-Or-Register $n.owner $n.email 'ngo_admin'
  if ($tok) { Ensure-Ngo $n $tok | Out-Null; Write-Host "  pending  $($n.name)" }
}
$rj = $data.rejected_ngo
$tok = Login-Or-Register $rj.owner $rj.email 'ngo_admin'
if ($tok) {
  $ngo = Ensure-Ngo $rj $tok
  if ($ngo -and $ngo.status -eq 'pending') { Send 'POST' "/admin/ngos/$($ngo.id)/reject" @{ reason = $rj.reason } $admin | Out-Null }
  Write-Host "  rejected $($rj.name)"
}
# a verified NGO with an unpublished draft
$draftTok = Login-Or-Register $data.ngos[0].owner $data.ngos[0].email 'ngo_admin'
$myc = @((Send 'GET' '/me/campaigns?limit=50' $null $draftTok).Json.data)
if (-not ($myc | Where-Object { $_.title -like 'Free eye*' -or $_.title -like 'Maternal*' })) {
  Send 'POST' '/campaigns' @{ title = 'Maternal health camps for 15 villages'; description = 'Antenatal check-ups, iron and calcium supplements and safe-delivery counselling for expectant mothers. (Draft, not yet published.)'
    category_id = $cats['healthcare']; target_amount = '400000.00'; min_donation = '100'; end_date = (Get-Date).AddDays(120).ToString('yyyy-MM-dd')
    tiers = @(@{ label = 'Supplements for a mother'; amount = '600'; impact_text = 'Iron and calcium for a whole pregnancy' }) } $draftTok | Out-Null
}

# ---------------------------------------------------------------- donors and donations
Write-Host '--- donors'
$donors = @()
foreach ($d in $data.donors) {
  $t = Login-Or-Register $d.name $d.email 'donor'
  if ($t) { $donors += [pscustomobject]@{ Name = $d.name; Email = $d.email; Token = $t } }
}
Write-Host "  $($donors.Count) donors ready"

function Give($donor, [string]$campaignId, [decimal]$amount, [bool]$anon) {
  $r = Send 'POST' "/campaigns/$campaignId/donate" @{ amount = $amount.ToString('0.00'); is_anonymous = $anon } $donor.Token
  if ($r.Status -ne 201) { return $null }
  $id = $r.Json.data.id; $order = $r.Json.data.checkout.order_id
  $p = Send 'POST' '/payments/mock/pay' @{ donation_id = $id; outcome = 'success' } $donor.Token
  $v = Send 'POST' '/payments/verify' @{ donation_id = $id; order_id = $order; payment_id = $p.Json.data.payment_id; signature = $p.Json.data.signature } $donor.Token
  if ($v.Status -eq 200) { $script:made.donations++; return $v.Json.data }
  return $null
}

Write-Host '--- donations'
$sizes = @(100, 250, 500, 500, 750, 1000, 1000, 1500, 2000, 2500, 5000)
foreach ($c in $campaigns) {
  $view = (Send 'GET' "/campaigns/$($c.Id)").Json.data
  if (-not $view -or [decimal]$view.raised_amount -gt 0) { continue }
  $goal = $c.Target * [decimal]$c.Funded
  $base = [Math]::Max(100, [Math]::Round([double]($goal / 24) / 100) * 100)
  $pool = @($c.Tiers) + @($sizes) + @(($base * 0.5), $base, ($base * 1.5), ($base * 2)) | ForEach-Object { [decimal]$_ }
  $raised = [decimal]0; $n = 0; $tries = 0
  while ($raised -lt $goal -and $n -lt 60 -and $tries -lt 90) {
    $tries++
    $amt = $pool[$rng.Next(0, $pool.Count)]
    if ($amt -gt 1000000) { $amt = 1000000 }
    if ($amt -lt 100) { $amt = 100 }
    if ($raised + $amt -gt $c.Target * [decimal]0.97) { break }
    $donor = $donors[$rng.Next(0, $donors.Count)]
    $res = Give $donor $c.Id $amt ($rng.NextDouble() -lt 0.15)
    if ($res) { $raised += $amt; $n++ }
  }
  Write-Host ("  {0,-62} {1,3} donations, raised {2,10:N0} of {3:N0}" -f $c.Title.Substring(0, [Math]::Min(60, $c.Title.Length)), $n, $raised, $c.Target)
}

# ---------------------------------------------------------------- a few failed, unpaid, refunded and monthly ones
if ($campaigns.Count -ge 3 -and $donors.Count -ge 4) {
  $existingExtras = Psql "select count(*) from donations where status in ('failed','refunded')"
  if ([int]$existingExtras -eq 0) {
    Write-Host '--- failed, unpaid, refunded and monthly gifts'
    for ($i = 0; $i -lt 3; $i++) {
      $r = Send 'POST' "/campaigns/$($campaigns[$i].Id)/donate" @{ amount = '1500.00' } $donors[$i + 1].Token
      if ($r.Status -eq 201) { Send 'POST' '/payments/mock/pay' @{ donation_id = $r.Json.data.id; outcome = 'failed' } $donors[$i + 1].Token | Out-Null }
    }
    for ($i = 0; $i -lt 2; $i++) { Send 'POST' "/campaigns/$($campaigns[$i + 3].Id)/donate" @{ amount = '2000.00' } $donors[$i + 4].Token | Out-Null }
    $refundable = Give $donors[6] $campaigns[5].Id 1200 $false
    if ($refundable) { Send 'POST' "/admin/donations/$($refundable.id)/refund" @{ reason = 'Donor entered the wrong amount and asked for a refund' } $admin | Out-Null }
    $refundable2 = Give $donors[7] $campaigns[8].Id 800 $false
    if ($refundable2) { Send 'POST' "/admin/donations/$($refundable2.id)/refund" @{ reason = 'Duplicate payment' } $admin | Out-Null }
    foreach ($i in 0, 4, 9) {
      $s = Send 'POST' '/subscriptions' @{ campaign_id = $campaigns[$i].Id; amount = '500.00' } $donors[0].Token
      if ($s.Status -eq 201) {
        $d = $s.Json.data.donation
        $p = Send 'POST' '/payments/mock/pay' @{ donation_id = $d.id; outcome = 'success' } $donors[0].Token
        Send 'POST' '/payments/verify' @{ donation_id = $d.id; order_id = $d.checkout.order_id; payment_id = $p.Json.data.payment_id; signature = $p.Json.data.signature } $donors[0].Token | Out-Null
      }
    }
  }
}

# ---------------------------------------------------------------- spread the donations over the last 45 days
Write-Host '--- spreading donation dates over the last 45 days'
Psql "UPDATE donations SET paid_at = x.t, created_at = x.t - interval '2 minutes' FROM (SELECT id, now() - (power(random(), 1.7) * 44 + 0.05) * interval '1 day' AS t FROM donations WHERE status IN ('success','refunded') AND paid_at > now() - interval '3 hours') x WHERE donations.id = x.id" | Out-Null
Psql "UPDATE donations SET created_at = now() - (random() * 5 + 0.1) * interval '1 day' WHERE status IN ('failed','initiated') AND created_at > now() - interval '3 hours'" | Out-Null

$stats = (Send 'GET' '/stats').Json.data
Write-Host ''
Write-Host "Done. This run created: $($script:made.ngos) NGOs, $($script:made.campaigns) campaigns, $($script:made.covers) photos, $($script:made.donations) donations." -ForegroundColor Green
Write-Host "Platform now: $($stats.verified_ngos) verified NGOs, $($stats.active_campaigns) live campaigns, $($stats.donors) donors, $($stats.donations) donations, Rs $($stats.total_raised) raised."
Write-Host ''
Write-Host "Log in with password '$pw' as: donor@demo.test (donor), ngo.aarogya@demo.test or ngo@demo.test (NGO admins), $AdminEmail / $AdminPassword (platform admin)."
