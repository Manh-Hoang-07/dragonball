# Convert-TileData.ps1
# Dot 3: tile grid + tileTop cho runtime.
# - Copy tile_map_data/<id> -> assets/map/j2me/map<id>.dat.
# - Dinh dang offline da dung trong converter baseline:
#   byte0=width, byte1=height, tiep theo width*height byte grid.
#   Mot so file co 1 byte du o cuoi va server cũ bo qua.
# - Dinh dang target: byte0=width, byte1=height, tiep theo width*height
#   byte grid (phuc vu TileGrid.docGrid).
# - Server cu doc dung h*w byte dau sau header 3 byte roi bo qua byte du.
# - Sinh assets/map/j2me/tile_top_<tileId>.dat tu tile_sets.json
#   (entry tileId == 2 cua tung set = tileTop).
# - Sinh core/.../map/MapTileIds.java: mapId -> tileId (tile_id trong
#   map_template; set index = tileId - 1).
# - KHONG ghi de file .dat co san neu khac offline (7 file dang sua tay:
#   39, 40, 41, 147, 153, 182, 200) tru khi -Force.
#
# Chay: powershell -NoProfile -ExecutionPolicy Bypass -File Convert-TileData.ps1 [-Force]

param(
    [string]$OfflineRoot = "D:\Projects\Sources\Nro-Offline_src",
    [string]$RepoRoot = (Split-Path -Parent (Split-Path -Parent $PSScriptRoot)),
    [switch]$Force
)

$ErrorActionPreference = "Stop"

$frontendRoot = Join-Path $RepoRoot "frontend\ngoc-rong-online"
$assetDir = Join-Path $frontendRoot "assets\map\j2me"
$baselineDir = Join-Path $frontendRoot "docs\_baseline\offline-maps"
$mapsJson = Join-Path $baselineDir "maps.json"
$tileSetsJson = Join-Path $baselineDir "tile_sets.json"
$tileSrcDir = Join-Path $OfflineRoot "src\data\girlkun\map\tile_map_data"
$tileIdsJava = Join-Path $frontendRoot "core\src\main\java\dragonball\game\map\MapTileIds.java"

if (-not (Test-Path $mapsJson)) { throw "Thieu $mapsJson (chay Convert-OfflineMaps.ps1 truoc)" }
if (-not (Test-Path $tileSetsJson)) { throw "Thieu $tileSetsJson" }
if (-not (Test-Path $tileSrcDir)) { throw "Thieu $tileSrcDir" }

$maps = Get-Content $mapsJson -Raw | ConvertFrom-Json
$tileSets = Get-Content $tileSetsJson -Raw | ConvertFrom-Json

$copied = 0; $unchanged = 0; $preserved = 0; $overwritten = 0; $missing = 0
$warnings = @(); $rows = @()

foreach ($m in ($maps | Sort-Object { $_.id })) {
    if (-not $m.tile -or -not $m.tile.width) {
        $missing++
        $warnings += "map $($m.id) ($($m.name)): khong co tile grid trong offline"
        $rows += "| $($m.id) | $($m.name) | - | missing |"
        continue
    }
    $srcPath = Join-Path $tileSrcDir ([string]$m.id)
    if (-not (Test-Path $srcPath)) {
        $missing++
        $warnings += "map $($m.id) ($($m.name)): thieu file tile_map_data/$($m.id)"
        $rows += "| $($m.id) | $($m.name) | $($m.tileId) | missing-file |"
        continue
    }
    $raw = [System.IO.File]::ReadAllBytes($srcPath)
    if ($raw.Length -lt 2) { throw "map $($m.id): file qua ngan ($($raw.Length) byte)" }
    $w = $raw[0] -band 0xFF
    $h = $raw[1] -band 0xFF
    if ($w -le 0 -or $h -le 0) { throw "map $($m.id): w/h khong hop le (w=$w h=$h)" }
    $need = 2 + $w * $h
    if ($raw.Length -lt $need) { throw "map $($m.id): thieu byte, can $need co $($raw.Length)" }
    $grid = $raw[0..($need - 1)]
    $extra = $raw.Length - $need
    $maxTile = 0
    foreach ($v in $grid[2..($grid.Length - 1)]) { if ($v -gt $maxTile) { $maxTile = $v } }

    $destPath = Join-Path $assetDir "map$($m.id).dat"
    $status = ""
    if (Test-Path $destPath) {
        $existing = [System.IO.File]::ReadAllBytes($destPath)
        if ($existing.Length -eq $grid.Length -and (-not (Compare-Object -ReferenceObject $existing -DifferenceObject $grid -PassThru))) {
            $status = "unchanged"; $unchanged++
        } elseif ($Force) {
            [System.IO.File]::WriteAllBytes($destPath, $grid)
            $status = "overwritten"; $overwritten++
            $warnings += "map $($m.id): ghi de file .dat co san bang offline (-Force)"
        } else {
            $status = "preserved-differs"; $preserved++
            $warnings += "map $($m.id) ($($m.name)): file .dat co san KHAC offline, giu nguyen (dung -Force de ghi de)"
        }
    } else {
        [System.IO.File]::WriteAllBytes($destPath, $grid)
        $status = "copied"; $copied++
    }
    if ($extra -gt 0) { $warnings += "map $($m.id) ($($m.name)): file offline thua $extra byte o cuoi, da cat ve $need byte" }
    $rows += "| $($m.id) | $($m.name) | $($m.tileId) | $status | w=$w h=$h maxTile=$maxTile extra=$extra |"
}

# tile_top_<tileId>.dat: byte 0 = count, tiep theo count byte gia tri.
$tileTopWritten = 0
foreach ($set in ($tileSets | Sort-Object { $_.setIndex })) {
    $tileId = $set.setIndex + 1
    $top = @($set.tileTop)
    if ($top.Count -gt 255) { throw "tileId ${tileId}: tileTop $($top.Count) > 255" }
    foreach ($v in $top) { if ($v -lt 0 -or $v -gt 255) { throw "tileId ${tileId}: gia tri tileTop $v khong hop le" } }
    $bytes = New-Object byte[] (1 + $top.Count)
    $bytes[0] = [byte]$top.Count
    for ($i = 0; $i -lt $top.Count; $i++) { $bytes[1 + $i] = [byte]$top[$i] }
    $destPath = Join-Path $assetDir "tile_top_$tileId.dat"
    $same = $false
    if (Test-Path $destPath) {
        $existing = [System.IO.File]::ReadAllBytes($destPath)
        $same = $existing.Length -eq $bytes.Length -and (-not (Compare-Object -ReferenceObject $existing -DifferenceObject $bytes -PassThru))
    }
    if (-not $same) {
        [System.IO.File]::WriteAllBytes($destPath, $bytes)
        $tileTopWritten++
    }
}

# MapTileIds.java: mapId -> tileId (chi map co tileId trong mad.sql).
$entries = @()
foreach ($m in ($maps | Sort-Object { $_.id })) {
    if ($null -ne $m.tile -and $m.tile.width -and
        $null -ne $m.tileId -and $m.tileId -ge 1 -and $m.tileId -le 31) {
        $entries += "        m.put($($m.id), $($m.tileId));"
    }
}
$java = @"
package dragonball.game.map;

import java.util.Collections;
import java.util.HashMap;
import java.util.Map;

/**
 * mapId -> tileId (tile_id cua map_template trong mad.sql).
 *
 * File sinh tu tools/offline-map-migration/Convert-TileData.ps1 tu
 * docs/_baseline/offline-maps/maps.json. Set index trong tile_set_info
 * = tileId - 1. Map khong co trong bang (vd 153, 182, 200 - khong co
 * trong map_template) tra 0: runtime fallback byte != 0 nhu cu.
 */
public final class MapTileIds {
    private MapTileIds() {}

    private static final Map<Integer, Integer> TILES = build();

    private static Map<Integer, Integer> build() {
        Map<Integer, Integer> m = new HashMap<>();
$( $entries -join "`r`n" )
        return Collections.unmodifiableMap(m);
    }

    /** tileId 1..31, hoac 0 neu map khong co tileId offline. */
    public static int tileIdFor(int mapId) {
        return TILES.getOrDefault(mapId, 0);
    }
}
"@
$java = $java -replace "`r`n", "`n"
$javaDir = Split-Path -Parent $tileIdsJava
if (-not (Test-Path $javaDir)) { New-Item -ItemType Directory -Path $javaDir -Force | Out-Null }
[System.IO.File]::WriteAllText($tileIdsJava, $java, (New-Object System.Text.UTF8Encoding $false))

$report = @"
# Tile data report (Dot 3)

Ngay: $(Get-Date -Format "yyyy-MM-dd HH:mm")
Nguon: $tileSrcDir + $tileSetsJson
Dich: $assetDir
Force: $($Force.IsPresent)

## Tong ket
- Copy moi: $copied
- Khong doi (giong offline): $unchanged
- Giu nguyen vi khac offline: $preserved
- Ghi de (-Force): $overwritten
- Thieu grid: $missing
- tile_top_*.dat ghi: $tileTopWritten / $($tileSets.Count) set
- MapTileIds.java: $($entries.Count) map co tileId

## Chi tiet
| id | name | tileId | trang thai | chi tiet |
|---|---|---|---|---|
$($rows -join "`n")

## Canh bao
$($warnings | ForEach-Object { "- $_" } | Out-String)
"@
$report = $report -replace "`r`n", "`n"
Set-Content -Path (Join-Path $baselineDir "TILE-DATA-REPORT.md") -Value $report -Encoding UTF8

Write-Host ("copied=" + $copied + " unchanged=" + $unchanged + " preserved=" + $preserved + " overwritten=" + $overwritten + " missing=" + $missing)
Write-Host ("tile_top ghi=" + $tileTopWritten + "/" + $tileSets.Count + "  MapTileIds=" + $entries.Count + " map")
Write-Host ("warnings=" + $warnings.Count)
Write-Host ("report: " + (Join-Path $baselineDir "TILE-DATA-REPORT.md"))



