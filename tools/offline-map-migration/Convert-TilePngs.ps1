#Requires -Version 5.1
# Extract tile PNGs from Nro-Offline src.zip (data/girlkun/res/x2/<tileId>$<tileValue>)
# into frontend assets as tile_<tileId>_<value>.png, one file per tile.
#
# Why x2: x2 is the 48x48 (2x) client resolution. x1 strips are 24x24 vertical
# strips whose layout cannot be mapped 1:1 from tile_set_info (the 4-byte
# tileId entries are bit flags, not strip indices). x2 names are explicit
# "<tileId>$<tileValue>", covering all 31 tileId sets (1..31) used by the
# 143 offline maps. x3/x4 use the same naming at 72/96 px.
#
# Idempotent: files that already exist byte-identical are skipped; changed
# files are only overwritten with -Force.
param(
    [string]$ZipPath = "D:\Projects\Sources\Nro-Offline_src\src.zip",
    [string]$OutputDir = "D:\Projects\Sources\dragonball\frontend\ngoc-rong-online\assets\map\j2me",
    [string]$ReportPath = "D:\Projects\Sources\dragonball\frontend\ngoc-rong-online\docs\_baseline\offline-maps\TILE-PNG-REPORT.md",
    [switch]$Force
)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression.FileSystem

if (-not (Test-Path $ZipPath)) { throw "Zip khong ton tai: $ZipPath" }
if (-not (Test-Path $OutputDir)) { New-Item -ItemType Directory -Force $OutputDir | Out-Null }
if (-not (Test-Path (Split-Path $ReportPath))) { New-Item -ItemType Directory -Force (Split-Path $ReportPath) | Out-Null }

$copied = 0; $unchanged = 0; $preserved = 0; $overwritten = 0; $missing = @()
$byTileId = @{}   # tileId -> list of values extracted
$badDims = @()

$zip = [System.IO.Compression.ZipFile]::OpenRead($ZipPath)
try {
    foreach ($entry in ($zip.Entries | Where-Object { $_.FullName -like 'data/girlkun/res/x2/*' -and $_.FullName -notlike '*/' })) {
        $name = ($entry.FullName -split '/')[-1]
        $parts = $name -split '\$'
        if ($parts.Count -ne 2 -or $parts[0] -notmatch '^\d+$' -or $parts[1] -notmatch '^\d+$') { continue }
        $tileId = [int]$parts[0]; $value = [int]$parts[1]
        if ($tileId -lt 1 -or $tileId -gt 31) { continue }
        $out = Join-Path $OutputDir ("tile_{0}_{1}.png" -f $tileId, $value)

        $stream = $entry.Open()
        try {
            $head = New-Object byte[] 24
            if ($stream.Read($head, 0, 24) -lt 24) { $missing += $name; continue }
            $w = ($head[16] -shl 24) -bor ($head[17] -shl 16) -bor ($head[18] -shl 8) -bor $head[19]
            $h = ($head[20] -shl 24) -bor ($head[21] -shl 16) -bor ($head[22] -shl 8) -bor $head[23]
            if ($w -ne 48 -or $h -ne 48) { $badDims += ("$name ${w}x${h}") }
            $rest = New-Object System.Collections.Generic.List[byte]
            $chunk = New-Object byte[] 8192
            while (($n = $stream.Read($chunk, 0, $chunk.Length)) -gt 0) {
                for ($i = 0; $i -lt $n; $i++) { [void]$rest.Add($chunk[$i]) }
            }
            $bytes = New-Object byte[] (24 + $rest.Count)
            [Array]::Copy($head, 0, $bytes, 0, 24)
            if ($rest.Count -gt 0) { [Array]::Copy($rest.ToArray(), 0, $bytes, 24, $rest.Count) }
        } finally { $stream.Dispose() }

        if (Test-Path $out) {
            $existing = [System.IO.File]::ReadAllBytes($out)
            if ($existing.Length -eq $bytes.Length -and -not (Compare-Object $existing $bytes)) {
                $unchanged++
            } elseif (-not $Force) {
                $preserved++
            } else {
                [System.IO.File]::WriteAllBytes($out, $bytes); $overwritten++
            }
        } else {
            [System.IO.File]::WriteAllBytes($out, $bytes); $copied++
        }
        if (-not $byTileId.ContainsKey($tileId)) { $byTileId[$tileId] = New-Object System.Collections.ArrayList }
        [void]$byTileId[$tileId].Add($value)
    }
} finally { $zip.Dispose() }

# Report: coverage per tileId + gaps known from maps.json (values used by
# offline grids but absent from res/x2, all confirmed missing in x3/x4 too).
$lines = @()
$lines += '# TILE-PNG-REPORT (res/x2 -> assets/map/j2me/tile_<tileId>_<value>.png)'
$lines += ''
$lines += ("Generated: {0}" -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'))
$lines += ("Source: {0}" -f $ZipPath)
$lines += ''
$lines += '## Summary'
$lines += ''
$lines += "- copied=$copied unchanged=$unchanged preserved=$preserved overwritten=$overwritten missing=$($missing.Count)"
$lines += "- badDims (non 48x48): $($badDims.Count) $($badDims -join ', ')"
$lines += "- tileId sets: $($byTileId.Keys.Count) (expected 31)"
$lines += ''
$lines += '## Coverage per tileId'
$lines += ''
foreach ($tid in 1..31) {
    if ($byTileId.ContainsKey($tid)) {
        $vals = $byTileId[$tid] | Sort-Object
        $lines += "- tileId $tid : $($vals.Count) tiles, range $($vals[0])..$($vals[-1])"
    } else {
        $lines += "- tileId $tid : MISSING"
    }
}
$lines += ''
$lines += '## Known gaps (grid values with no PNG in x2/x3/x4)'
$lines += ''
$lines += '- tileId 23 value 42: map 88 (Hanh Tinh 4 Sao Den) only; asset missing in all versions.'
$lines += '- tileId 24 value 23: maps 105, 106, 107 (snow maps) only.'
$lines += '- tileId 25 value 23: maps 87, 108, 109, 110, 152, 164 only.'
$lines += '- tileId 27 value 17: maps 131, 132, 133 (Yardart) only.'
$lines += '- Renderer skips missing tiles (transparent), keeps hitbox via tileTop.'
$lines += ''
$lines += '## Fallback note'
$lines += ''
$lines += 'Maps 39/40/41/153/182/200 have no tileId in map_template; they keep'
$lines += 'the legacy strip renderer (strip1/5/9/17/29.png) via MapTileJ2me.'
$lines += 'Maps 126/145/173 have a tileId but no tile grid in offline data.'
$lines += ''
[System.IO.File]::WriteAllText($ReportPath, ($lines -join "`r`n") + "`r`n", (New-Object System.Text.UTF8Encoding $false))
Write-Host "copied=$copied unchanged=$unchanged preserved=$preserved overwritten=$overwritten missing=$($missing.Count) badDims=$($badDims.Count) tileIds=$($byTileId.Keys.Count)"
