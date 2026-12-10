# Copies the generated photos from the artifact folder into demo/raw, then writes compact JPEGs
# (1280 px wide, quality 82) into demo/images, which is what the seeding script and the app use.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
$root = Split-Path $PSScriptRoot -Parent
$src = 'C:\Users\ASUS\.gemini\antigravity\brain\4c26e4f4-cdde-4f33-9b24-711981590311'
$raw = Join-Path $root 'demo\raw'
$out = Join-Path $root 'demo\images'
New-Item -ItemType Directory -Force -Path $raw, $out | Out-Null
$codec = [System.Drawing.Imaging.ImageCodecInfo]::GetImageEncoders() | Where-Object { $_.MimeType -eq 'image/jpeg' }
$params = New-Object System.Drawing.Imaging.EncoderParameters 1
$params.Param[0] = New-Object System.Drawing.Imaging.EncoderParameter ([System.Drawing.Imaging.Encoder]::Quality), 82L
Get-ChildItem $src -Filter '*_*_*.jpg' | Where-Object { $_.Name -match '^[a-z]+_[a-z0-9_]+_\d{10,}\.jpg$' } | Sort-Object LastWriteTime | ForEach-Object {
  $name = (($_.Name -replace '_\d{10,}\.jpg$', '') -replace '_v\d+$', '') -replace '_', '-'
  Copy-Item $_.FullName (Join-Path $raw "$name.jpg") -Force
  $img = [System.Drawing.Image]::FromFile($_.FullName)
  $w = [Math]::Min(1280, $img.Width); $h = [int]($img.Height * $w / $img.Width)
  $bmp = New-Object System.Drawing.Bitmap $w, $h
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.InterpolationMode = 'HighQualityBicubic'; $g.DrawImage($img, 0, 0, $w, $h); $g.Dispose()
  $dest = Join-Path $out "$name.jpg"
  $bmp.Save($dest, $codec, $params)
  $bmp.Dispose(); $img.Dispose()
  '{0,-34} {1}x{2}  {3:N0} KB' -f "$name.jpg", $w, $h, ((Get-Item $dest).Length / 1KB)
}
