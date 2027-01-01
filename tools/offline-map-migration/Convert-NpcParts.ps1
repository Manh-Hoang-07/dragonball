# Convert-NpcParts.ps1 — trich bang `part` tu mad.sql (sql.zip) sang
# npc_parts.json + trich icon/x1/*.png tu src.zip sang assets/icon/x1/.
#
# part(id, TYPE, DATA): TYPE 0=head, 1=body, 2=leg (xem
# Template$Part / Template$PartDetail: iconId, dx, dy).
# DATA la JSON '[ [iconId, dx, dy], ... ]'. npc_template.head/body/leg
# la id cua bang part nay. Client ve NPC offline bang PartDetail
# (NpcOfflineRenderer) thay vi asset theo ten.
#
# Idempotent: icon khong ghi de file giong byte cu; npc_parts.json
# ghi lai neu khac byte cu. -Force de ghi de icon.

param(
    [string]$SqlZip = "D:\Projects\Sources\Nro-Offline_src\sql.zip",
    [string]$SrcZip = "D:\Projects\Sources\Nro-Offline_src\src.zip",
    [string]$JsonOut = "D:\Projects\Sources\dragonball\frontend\ngoc-rong-online\assets\data\npc_parts.json",
    [string]$IconDest = "D:\Projects\Sources\dragonball\frontend\ngoc-rong-online\assets\icon\x1",
    [switch]$Force
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.IO.Compression.FileSystem
if (-not (Test-Path $SqlZip)) { throw "Khong thay sql.zip: $SqlZip" }
if (-not (Test-Path $SrcZip)) { throw "Khong thay src.zip: $SrcZip" }
New-Item -ItemType Directory -Force -Path (Split-Path $JsonOut) | Out-Null
New-Item -ItemType Directory -Force -Path $IconDest | Out-Null

# --- 1. Trich part tu mad.sql ---
$zip = [System.IO.Compression.ZipFile]::OpenRead($SqlZip)
$madEntry = $zip.Entries | Where-Object { $_.FullName -eq "mad.sql" } | Select-Object -First 1
if (-not $madEntry) { $zip.Dispose(); throw "mad.sql khong nam trong sql.zip" }
$sr = New-Object System.IO.StreamReader($madEntry.Open(), [System.Text.Encoding]::UTF8)
$sql = $sr.ReadToEnd(); $sr.Close(); $zip.Dispose()

$lines = $sql -split "`r?`n"
$parts = New-Object System.Collections.Generic.List[object]
$inPart = $false
foreach ($line in $lines) {
    $t = $line.Trim()
    if ($t -match '^INSERT INTO `part`') { $inPart = $true; continue }
    if ($inPart -and $t -match '^INSERT INTO ') { $inPart = $false }
    if (-not $inPart) { continue }
    if ($t -notmatch '^\((\d+),\s*(\d+),\s*''(\[\[.*\]\])''\s*,?\s*\)?,?\s*$') { continue }
    $id = [int]$matches[1]; $type = [int]$matches[2]
    $data = $matches[3] | ConvertFrom-Json
    $details = @($data | ForEach-Object { [PSCustomObject]@{ iconId = [int]$_[0]; dx = [int]$_[1]; dy = [int]$_[2] } })
    $parts.Add([PSCustomObject]@{ id = $id; type = $type; details = $details })
}
if ($parts.Count -lt 1000) { throw "Part parse qua it: $($parts.Count)" }
$json = $parts | ConvertTo-Json -Depth 4
if (-not (Test-Path $JsonOut) -or (Get-Content -Raw $JsonOut) -ne $json) {
    [System.IO.File]::WriteAllText($JsonOut, $json, (New-Object System.Text.UTF8Encoding($false)))
    Write-Host "npc_parts.json: ghi $($parts.Count) part -> $JsonOut"
} else {
    Write-Host ('npc_parts.json: khong doi (' + $parts.Count + ' part)')
}

# --- 2. Trich icon/x1/*.png ---
$z = [System.IO.Compression.ZipFile]::OpenRead($SrcZip)
$copied = 0; $unchanged = 0
try {
    $entries = $z.Entries | Where-Object { $_.FullName -match '^data/girlkun/icon/x1/(\d+)\.png$' }
    foreach ($e in $entries) {
        if ($e.FullName -notmatch 'x1/(\d+)\.png$') { continue }
        $destFile = Join-Path $IconDest ($matches[1] + '.png')
        $s = $e.Open(); $ms = New-Object System.IO.MemoryStream
        $s.CopyTo($ms); $s.Close()
        $bytes = $ms.ToArray()
        if ((Test-Path $destFile) -and -not $Force) {
            $existing = [System.IO.File]::ReadAllBytes($destFile)
            if ($existing.Length -eq $bytes.Length) {
                $same = $true
                for ($i = 0; $i -lt $bytes.Length; $i++) {
                    if ($existing[$i] -ne $bytes[$i]) { $same = $false; break }
                }
                if ($same) { $unchanged++; continue }
            }
        }
        [System.IO.File]::WriteAllBytes($destFile, $bytes)
        $copied++
    }
} finally { $z.Dispose() }
Write-Host "icon/x1 PNGs: copied=$copied unchanged=$unchanged dest=$IconDest"
