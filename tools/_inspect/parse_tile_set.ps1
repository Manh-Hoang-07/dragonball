$ErrorActionPreference = 'Stop'
$base = 'D:\Projects\Sources\Nro-Offline_src\src\data\girlkun\map'

function Read-TileSetInfo($path) {
    $b = [System.IO.File]::ReadAllBytes($path)
    $pos = 0
    $count = $b[$pos++] -band 0xFF
    Write-Host ("{0}: tileIdCount={1} totalBytes={2}" -f (Split-Path $path -Leaf), $count, $b.Length)
    $allSets = @()
    for ($s = 0; $s -lt $count; $s++) {
        $numTiles = $b[$pos++] -band 0xFF
        $entries = @()
        for ($k = 0; $k -lt $numTiles; $k++) {
            $tileId = [System.BitConverter]::ToInt32($b, $pos); $pos += 4
            $numVal = $b[$pos++] -band 0xFF
            $v = @()
            for ($j = 0; $j -lt $numVal; $j++) { $v += ($b[$pos++] -band 0xFF) }
            $entries += ('tileId={0} numVal={1} vals=[{2}]' -f $tileId, $numVal, ($v -join ','))
        }
        $line = ('set[{0}] numTiles={1} :: {2}' -f $s, $numTiles, ($entries -join ' | '))
        Write-Host $line
        $allSets += $line
    }
    Write-Host ("bytes consumed: {0} / {1}, leftover: {2}" -f $pos, $b.Length, ($b.Length - $pos))
    return $allSets
}

$info = Read-TileSetInfo "$base\tile_set_info"
$info1 = Read-TileSetInfo "$base\tile_set_info1"

# Compare the two tile_set files (do they differ only in first byte count?)
$a = [System.IO.File]::ReadAllBytes("$base\tile_map_data\0")
$bb = [System.IO.File]::ReadAllBytes("$base\tile_map_data\1")
Write-Host ("len0={0} len1={1}" -f $a.Length, $bb.Length)
for ($i = 0; $i -lt [Math]::Min($a.Length, $bb.Length); $i++) {
    if ($a[$i] -ne $bb[$i]) {
        Write-Host ('first diff at index {0}: file0={1} file1={2}' -f $i, $a[$i], $bb[$i])
        break
    }
}

# Check: for each tile_map_data, does byte2 (numTileOfMap) equal tile_set numTiles for that tile_id?
# tile_id comes from map_template; for now just print stats: distribution of byte2 values.
$dist = @{}
foreach ($f in Get-ChildItem "$base\tile_map_data" -File) {
    $bytes = [System.IO.File]::ReadAllBytes($f.FullName)
    $k = $bytes[2]
    if ($dist.ContainsKey($k)) { $dist[$k]++ } else { $dist[$k] = 1 }
}
Write-Host '--- byte2 (numTileOfMap) distribution ---'
$dist.GetEnumerator() | Sort-Object Name | ForEach-Object { Write-Host ("  numTileOfMap={0} : {1} files" -f $_.Name, $_.Value) }
