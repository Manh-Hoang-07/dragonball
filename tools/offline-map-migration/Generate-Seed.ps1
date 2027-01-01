# Sinh backend/seeds/offline_maps_seed.sql tu JSON cua converter (Dot 1).
# Chay sau Convert-OfflineMaps.ps1. Idempotent: INSERT ... ON CONFLICT DO UPDATE
# cho map_bases/map_tilesets/map_tile_grids/map_spawn_items/map_effects/map_npcs;
# DELETE + INSERT cho map_zones/map_waypoints/map_npc_spawns/map_mob_spawns
# theo map_id de chay lai khong tao trung va khong con row cu.
# Chay: powershell -ExecutionPolicy Bypass -File tools/offline-map-migration/Generate-Seed.ps1
# Tu quyen: -InputRoot (mac dinh docs/_baseline/offline-maps), -OutputPath.

param(
    [string]$InputRoot = '',
    [string]$OutputPath = ''
)

$ErrorActionPreference = 'Stop'

if (-not $InputRoot) {
    $repoRoot = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
    $InputRoot = Join-Path $repoRoot 'frontend\ngoc-rong-online\docs\_baseline\offline-maps'
}
if (-not $OutputPath) {
    $repoRoot = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
    $OutputPath = Join-Path $repoRoot 'backend\seeds\offline_maps_seed.sql'
}

function Sql-Str {
    param([string]$s)
    if ($null -eq $s) { return 'NULL' }
    return "'" + $s.Replace("'", "''") + "'"
}
function Sql-Int {
    param($v)
    if ($null -eq $v -or $v -eq '') { return '0' }
    return [int]$v
}
function Sql-Bool {
    param($v)
    if ($v -eq $true -or $v -eq 1 -or $v -eq '1' -or $v -eq 'true') { return 'TRUE' } else { return 'FALSE' }
}

$maps = Get-Content (Join-Path $InputRoot 'maps.json') -Raw | ConvertFrom-Json
$npcs = Get-Content (Join-Path $InputRoot 'npc_templates.json') -Raw | ConvertFrom-Json
$tileSets = Get-Content (Join-Path $InputRoot 'tile_sets.json') -Raw | ConvertFrom-Json

$sb = New-Object System.Text.StringBuilder
[void]$sb.AppendLine('-- Seed offline maps (Dot 2) — sinh tu tools/offline-map-migration/Generate-Seed.ps1')
[void]$sb.AppendLine('-- Tu JSON: ' + $InputRoot)
[void]$sb.AppendLine('-- Chay sau backend/migrations/2027-01-01_offline_maps.sql. Idempotent.')
[void]$sb.AppendLine('BEGIN;')
[void]$sb.AppendLine('')

# ---------- map_bases ----------
[void]$sb.AppendLine('-- map_bases: 149 map (upsert theo id game)')
$vals = @()
foreach ($m in $maps) {
    $vals += "  (" + (Sql-Int $m.id) + ', ' + (Sql-Str $m.name) + ', ' + (Sql-Int $m.zones) + ', ' +
        (Sql-Int $m.maxPlayer) + ', ' + (Sql-Int $m.type) + ', ' + (Sql-Int $m.planetId) + ', ' +
        (Sql-Int $m.bgType) + ', ' + (Sql-Int $m.tileId) + ', ' + (Sql-Int $m.bgId) + ', ' +
        (Sql-Bool (@($m.itemBg).Count -gt 0)) + ', ' + (Sql-Bool (@($m.effects).Count -gt 0)) + ', ' +
        (Sql-Bool ($null -ne $m.tile)) + ', now(), now())'
}
[void]$sb.AppendLine('INSERT INTO map_bases (id, name, zones, max_player, map_type, planet_id, bg_type, tile_id, bg_id, has_item_bg, has_effect, has_tile_grid, created_at, updated_at) VALUES')
[void]$sb.AppendLine(($vals -join ",`n"))
[void]$sb.AppendLine('ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, zones = EXCLUDED.zones, max_player = EXCLUDED.max_player, map_type = EXCLUDED.map_type, planet_id = EXCLUDED.planet_id, bg_type = EXCLUDED.bg_type, tile_id = EXCLUDED.tile_id, bg_id = EXCLUDED.bg_id, has_item_bg = EXCLUDED.has_item_bg, has_effect = EXCLUDED.has_effect, has_tile_grid = EXCLUDED.has_tile_grid, updated_at = now();')
[void]$sb.AppendLine('')

# ---------- map_zones ----------
[void]$sb.AppendLine('-- map_zones: tung zone (index) cua moi map')
$vals = @()
foreach ($m in $maps) {
    for ($z = 0; $z -lt [int]$m.zones; $z++) {
        $vals += "  (" + (Sql-Int $m.id) + ', ' + $z + ', now(), now())'
    }
}
[void]$sb.AppendLine('DELETE FROM map_zones;')
[void]$sb.AppendLine('INSERT INTO map_zones (map_id, zone_index, created_at, updated_at) VALUES')
[void]$sb.AppendLine(($vals -join ",`n"))
[void]$sb.AppendLine('ON CONFLICT (map_id, zone_index) DO NOTHING;')
[void]$sb.AppendLine('')

# ---------- map_waypoints ----------
[void]$sb.AppendLine('-- map_waypoints')
$vals = @()
foreach ($m in $maps) {
    foreach ($w in @($m.waypoints)) {
        $vals += "  (" + (Sql-Int $m.id) + ', ' + (Sql-Str $w.name) + ', ' + (Sql-Int $w.minX) + ', ' +
            (Sql-Int $w.minY) + ', ' + (Sql-Int $w.maxX) + ', ' + (Sql-Int $w.maxY) + ', ' +
            (Sql-Bool $w.isEnter) + ', ' + (Sql-Bool $w.isOffline) + ', ' + (Sql-Int $w.goMap) + ', ' +
            (Sql-Int $w.goX) + ', ' + (Sql-Int $w.goY) + ', now(), now())'
    }
}
if ($vals.Count -gt 0) {
    [void]$sb.AppendLine('DELETE FROM map_waypoints;')
    [void]$sb.AppendLine('INSERT INTO map_waypoints (map_id, name, min_x, min_y, max_x, max_y, is_enter, is_offline, go_map, go_x, go_y, created_at, updated_at) VALUES')
    [void]$sb.AppendLine(($vals -join ",`n"))
    [void]$sb.AppendLine('ON CONFLICT (map_id, name, min_x, min_y, max_x, max_y) DO NOTHING;')
}
[void]$sb.AppendLine('')

# ---------- map_npcs ----------
[void]$sb.AppendLine('-- map_npcs: npc_template')
$vals = @()
foreach ($n in $npcs) {
    $vals += "  (" + (Sql-Int $n.id) + ', ' + (Sql-Str $n.name) + ', ' + (Sql-Int $n.head) + ', ' +
        (Sql-Int $n.body) + ', ' + (Sql-Int $n.leg) + ', ' + (Sql-Int $n.avatar) + ', now(), now())'
}
[void]$sb.AppendLine('INSERT INTO map_npcs (id, name, head, body, leg, avatar, created_at, updated_at) VALUES')
[void]$sb.AppendLine(($vals -join ",`n"))
[void]$sb.AppendLine('ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, head = EXCLUDED.head, body = EXCLUDED.body, leg = EXCLUDED.leg, avatar = EXCLUDED.avatar, updated_at = now();')
[void]$sb.AppendLine('')

# ---------- map_npc_spawns ----------
[void]$sb.AppendLine('-- map_npc_spawns')
$vals = @()
foreach ($m in $maps) {
    foreach ($n in @($m.npcs)) {
        $vals += "  (" + (Sql-Int $n.npcId) + ', ' + (Sql-Int $m.id) + ', ' + (Sql-Int $n.x) + ', ' + (Sql-Int $n.y) + ', now(), now())'
    }
}
if ($vals.Count -gt 0) {
    [void]$sb.AppendLine('DELETE FROM map_npc_spawns;')
    [void]$sb.AppendLine('INSERT INTO map_npc_spawns (npc_id, map_id, x, y, created_at, updated_at) VALUES')
    [void]$sb.AppendLine(($vals -join ",`n"))
    [void]$sb.AppendLine('ON CONFLICT (npc_id, map_id, x, y) DO NOTHING;')
}
[void]$sb.AppendLine('')

# ---------- map_mob_spawns ----------
[void]$sb.AppendLine('-- map_mob_spawns')
$vals = @()
foreach ($m in $maps) {
    foreach ($mb in @($m.mobs)) {
        $vals += "  (" + (Sql-Int $m.id) + ', ' + (Sql-Int $mb.mobTemp) + ', ' + (Sql-Int $mb.level) + ', ' +
            (Sql-Int $mb.hp) + ', ' + (Sql-Int $mb.x) + ', ' + (Sql-Int $mb.y) + ', now(), now())'
    }
}
if ($vals.Count -gt 0) {
    [void]$sb.AppendLine('DELETE FROM map_mob_spawns;')
    [void]$sb.AppendLine('INSERT INTO map_mob_spawns (map_id, mob_template, level, hp, x, y, created_at, updated_at) VALUES')
    [void]$sb.AppendLine(($vals -join ",`n"))
    [void]$sb.AppendLine('ON CONFLICT (map_id, mob_template, x, y) DO NOTHING;')
}
[void]$sb.AppendLine('')

# ---------- map_tilesets ----------
[void]$sb.AppendLine('-- map_tilesets: metadata tile_set_info')
$vals = @()
foreach ($t in $tileSets) {
    $topJson = ($t.tileTop | ConvertTo-Json -Compress)
    $entriesJson = ($t.entries | ConvertTo-Json -Compress -Depth 4)
    $vals += "  (" + (Sql-Int $t.setIndex) + ', ' + (Sql-Str $topJson) + '::jsonb, ' + (Sql-Str $entriesJson) + '::jsonb, now(), now())'
}
[void]$sb.AppendLine('INSERT INTO map_tilesets (id, tile_top, entries, created_at, updated_at) VALUES')
[void]$sb.AppendLine(($vals -join ",`n"))
[void]$sb.AppendLine('ON CONFLICT (id) DO UPDATE SET tile_top = EXCLUDED.tile_top, entries = EXCLUDED.entries, updated_at = now();')
[void]$sb.AppendLine('')

# ---------- map_tile_grids ----------
$valsGrid = @()
foreach ($m in $maps) {
    if ($m.tile) {
        $valsGrid += "  (" + (Sql-Int $m.id) + ', ' + (Sql-Int $m.tile.width) + ', ' + (Sql-Int $m.tile.height) + ', ' +
            (Sql-Int $m.tile.pixelWidth) + ', ' + (Sql-Int $m.tile.pixelHeight) + ', ' + (Sql-Str $m.tile.status) + ', ' +
            (Sql-Int $m.tile.expectedBytes) + ', ' + (Sql-Int $m.tile.actualBytes) + ', ' + (Sql-Int $m.tile.maxTile) + ', now(), now())'
    }
}
[void]$sb.AppendLine('-- map_tile_grids')
[void]$sb.AppendLine('DELETE FROM map_tile_grids;')
if ($valsGrid.Count -gt 0) {
    [void]$sb.AppendLine('INSERT INTO map_tile_grids (map_id, width, height, pixel_width, pixel_height, status, expected_bytes, actual_bytes, max_tile, created_at, updated_at) VALUES')
    [void]$sb.AppendLine(($valsGrid -join ",`n"))
    [void]$sb.AppendLine('ON CONFLICT (map_id) DO NOTHING;')
}
[void]$sb.AppendLine('')

# ---------- map_spawn_items (Dot 4: chi tiet item_bg_map_data) ----------
# entry_index = thu tu record trong file; f0/f1/f2 la 3 short BE thieu nghia
# (runtime khong doan nghia khi chua co asset background).
$valsItem = @()
foreach ($m in $maps) {
    $idx = 0
    foreach ($r in @($m.itemBg)) {
        $valsItem += "  (" + (Sql-Int $m.id) + ', ' + (Sql-Int $idx) + ', ' +
            (Sql-Int $r.f0) + ', ' + (Sql-Int $r.f1) + ', ' + (Sql-Int $r.f2) + ', now(), now())'
        $idx++
    }
}
[void]$sb.AppendLine('-- map_spawn_items: chi tiet item_bg_map_data (Dot 4)')
[void]$sb.AppendLine('DELETE FROM map_spawn_items;')
if ($valsItem.Count -gt 0) {
    [void]$sb.AppendLine('INSERT INTO map_spawn_items (map_id, entry_index, f0, f1, f2, created_at, updated_at) VALUES')
    [void]$sb.AppendLine(($valsItem -join ",`n"))
    [void]$sb.AppendLine('ON CONFLICT (map_id, entry_index) DO NOTHING;')
}
[void]$sb.AppendLine('')

# ---------- map_effects (Dot 4: chi tiet eff_map) ----------
$valsEff = @()
foreach ($m in $maps) {
    $idx = 0
    foreach ($e in @($m.effects)) {
        $valsEff += "  (" + (Sql-Int $m.id) + ', ' + (Sql-Int $idx) + ', ' +
            (Sql-Str $e.kind) + ', ' + (Sql-Str $e.payload) + ', now(), now())'
        $idx++
    }
}
[void]$sb.AppendLine('-- map_effects: chi tiet eff_map (Dot 4)')
[void]$sb.AppendLine('DELETE FROM map_effects;')
if ($valsEff.Count -gt 0) {
    [void]$sb.AppendLine('INSERT INTO map_effects (map_id, entry_index, kind, payload, created_at, updated_at) VALUES')
    [void]$sb.AppendLine(($valsEff -join ",`n"))
    [void]$sb.AppendLine('ON CONFLICT (map_id, entry_index) DO NOTHING;')
}
[void]$sb.AppendLine('')
[void]$sb.AppendLine('COMMIT;')

$dir = Split-Path $OutputPath -Parent
if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Force $dir | Out-Null }
[System.IO.File]::WriteAllText($OutputPath, $sb.ToString(), [System.Text.UTF8Encoding]::new($true))
Write-Host "Da sinh: $OutputPath"
Write-Host "  map_bases: $($maps.Count)  zones: $(($maps | ForEach-Object { $_.zones } | Measure-Object -Sum).Sum)  waypoints: $(($maps | ForEach-Object { @($_.waypoints).Count } | Measure-Object -Sum).Sum)"
Write-Host "  map_npcs: $($npcs.Count)  npc_spawns: $(($maps | ForEach-Object { @($_.npcs).Count } | Measure-Object -Sum).Sum)  mob_spawns: $(($maps | ForEach-Object { @($_.mobs).Count } | Measure-Object -Sum).Sum)"
Write-Host "  tilesets: $($tileSets.Count)  tile_grids: $($valsGrid.Count)  spawn_items: $($valsItem.Count)  effects: $($valsEff.Count)"
Write-Host "  item_bg maps: $(@($maps | Where-Object { @($_.itemBg).Count -gt 0 }).Count)  effect maps: $(@($maps | Where-Object { @($_.effects).Count -gt 0 }).Count)"