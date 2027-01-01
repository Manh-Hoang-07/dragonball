# Convert-BgEffect.ps1
# Dot 4: background/effect cho runtime.
# - Copy item_bg_map_data/<id> -> assets/map/j2me/item_bg_<id>.dat
# - Copy eff_map/<id>          -> assets/map/j2me/eff_<id>.dat
# Byte copy 1:1 (format da kiem chung trong Convert-OfflineMaps.ps1:
# item_bg: byte 0 + byte count + record 6 byte (3 short BE);
# eff_map: byte 0 + byte count + record 2 chuoi BE-length-prefixed).
# Chi copy khi khac (idempotent); -Force ghi de.
# JSON chi tiet nam trong docs/_baseline/offline-maps/maps.json
# (itemBg / effects) va seed backend/seeds/offline_maps_seed.sql.
#
# Chay: powershell -NoProfile -ExecutionPolicy Bypass -File Convert-BgEffect.ps1 [-Force]

param(
    [string]$OfflineRoot = "D:\Projects\Sources\Nro-Offline_src",
    [string]$RepoRoot = (Split-Path -Parent (Split-Path -Parent $PSScriptRoot)),
    [switch]$Force
)

$ErrorActionPreference = "Stop"

$assetDir = Join-Path $RepoRoot "frontend\ngoc-rong-online\assets\map\j2me"
$mapDir = Join-Path $OfflineRoot "src\data\girlkun\map"
$baselineDir = Join-Path $RepoRoot "frontend\ngoc-rong-online\docs\_baseline\offline-maps"

if (-not (Test-Path $mapDir)) { throw "Thieu $mapDir" }

function Copy-IfChanged {
    param([string]$src, [string]$dest, [string]$label)
    if (-not (Test-Path $src)) { return "missing" }
    $srcBytes = [System.IO.File]::ReadAllBytes($src)
    if (Test-Path $dest) {
        $existing = [System.IO.File]::ReadAllBytes($dest)
        if ($existing.Length -eq $srcBytes.Length -and (-not (Compare-Object -ReferenceObject $existing -DifferenceObject $srcBytes -PassThru))) {
            return "unchanged"
        }
        if ($Force) {
            [System.IO.File]::WriteAllBytes($dest, $srcBytes)
            return "overwritten"
        }
        return "preserved-differs"
    }
    [System.IO.File]::WriteAllBytes($dest, $srcBytes)
    return "copied"
}

$copied = 0; $unchanged = 0; $preserved = 0; $overwritten = 0; $missing = 0
$warnings = @()

foreach ($pair in @(
    @{ SrcDir = "item_bg_map_data"; DestPrefix = "item_bg_"; Label = "item_bg_map_data" },
    @{ SrcDir = "eff_map"; DestPrefix = "eff_"; Label = "eff_map" }
)) {
    foreach ($f in Get-ChildItem (Join-Path $mapDir $pair.SrcDir) -File | Sort-Object { [int]$_.Name }) {
        $status = Copy-IfChanged -src $f.FullName -dest (Join-Path $assetDir ($pair.DestPrefix + $f.Name + ".dat")) -label $pair.Label
        switch ($status) {
            "copied" { $copied++ }
            "unchanged" { $unchanged++ }
            "overwritten" { $overwritten++; $warnings += "$($pair.Label)/$($f.Name): ghi de (-Force)" }
            "preserved-differs" { $preserved++; $warnings += "$($pair.Label)/$($f.Name): file .dat co san khac offline, giu nguyen" }
            "missing" { $missing++ }
        }
    }
}

$report = @"
# Bg / Effect data report (Dot 4)

Ngay: $(Get-Date -Format "yyyy-MM-dd HH:mm")
Nguon: $mapDir
Dich: $assetDir
Force: $($Force.IsPresent)

## Tong ket
- Copy moi: $copied
- Khong doi: $unchanged
- Giu nguyen vi khac: $preserved
- Ghi de (-Force): $overwritten
- Thieu: $missing

## Format (kiem chung tren 146 file item_bg + 142 file eff_map)
- item_bg_map_data/<id>: byte 0 (0), byte 1 = count, roi count record
  6 byte = 3 short big-endian (f0, f1, f2). Kiem chung: 2 + 6*count
  == file length tren ca 146 file.
- eff_map/<id>: byte 0 (0), byte 1 = count, roi count record, moi
  record = 2 chuoi ASCII co do-dai big-endian (short len + bytes).
  Chuoi 1 = kind ('eff' | 'beff'), chuoi 2 = payload. Parse khop
  cuoi file tren ca 142 file.
- JSON chi tiet: frontend/ngoc-rong-online/docs/_baseline/offline-maps/maps.json
  (itemBg / effects). Seed DB: backend/seeds/offline_maps_seed.sql.

## Canh bao
$($warnings | ForEach-Object { "- $_" } | Out-String)
"@
$report = $report -replace "`r`n", "`n"
Set-Content -Path (Join-Path $baselineDir "BG-EFFECT-REPORT.md") -Value $report -Encoding UTF8

Write-Host ("copied=" + $copied + " unchanged=" + $unchanged + " preserved=" + $preserved + " overwritten=" + $overwritten + " missing=" + $missing)
Write-Host ("warnings=" + $warnings.Count)
Write-Host ("report: " + (Join-Path $baselineDir "BG-EFFECT-REPORT.md"))
