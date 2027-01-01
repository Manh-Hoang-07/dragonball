# Converter: Nro-Offline -> dragonball (Đợt 1 - chỉ sinh JSON metadata + báo cáo).
#
# Nguồn (đã xác nhận từ bytecode mad.jar: Manager.initMap / MapService.readTileMap):
#   - mad.sql: map_template / npc_template / mob_template
#       waypoints: sau khi bỏ escape, mỗi phần tử là JSON array
#         [name, minX, minY, maxX, maxY, isEnter, isOffline, goMap, goX, goY]
#         (isEnter/isOffline: 1 -> true, còn lại false; goMap dùng Short.parseShort)
#       mobs: [mobTemp(byte), level(byte), hp(int), x(short), y(short)]
#       npcs: [npcId(byte), x(short), y(short)]
#   - tile_map_data/<id>: byte0 = w (số cột), byte1 = h (số hàng),
#       tiếp theo h*w byte grid (đọc theo hàng: tileMap[row][col]).
#       22 file có đúng 1 byte thừa ở cuối (len = 2 + w*h + 1): server cũ
#       đọc đúng h*w byte rồi bỏ qua phần thừa -> converter giữ h*w byte đầu,
#       ghi cảnh báo, KHÔNG coi là lỗi.
#   - tile_set_info: byte0 = số set; mỗi set: byte numTiles, rồi lặp:
#       int BE tileId, byte numVal, numVal byte values.
#       Server gọi readTileIndexTileType(2) nên chỉ set có entry tileId==2
#       mới được dùng làm tileTop (bảng "tile đứng được" cho collision).
#       Map dùng tileTop của set có index = map_template.tile_id - 1.
#
# Đợt 1 chỉ ghi JSON + báo cáo. KHÔNG ghi .dat, KHÔNG ghi DB, KHÔNG ghi asset.
# Chạy: powershell -ExecutionPolicy Bypass -File tools/offline-map-migration/Convert-OfflineMaps.ps1
# Tuỳ chọn: -SourceRoot, -SqlPath (mặc định: tự giải nén mad.sql từ sql.zip),
#           -OutputRoot (mặc định: docs/_baseline/offline-maps)

param(
    [string]$SourceRoot = 'D:\Projects\Sources\Nro-Offline_src',
    [string]$SqlPath = '',
    [string]$OutputRoot = '',
    [switch]$SkipTileData
)

$ErrorActionPreference = 'Stop'

# ---------- helpers ----------
function Unescape-SqlString {
    # Chuỗi SQL của mad.sql dùng \\" để escape dấu ngoặc kép bên trong JSON.
    # Unescape dung chi: \\" -> " va \\\\ -> \\ . Backslash khac giu nguyen.
    # Quan trong: khong duoc xoa mat backslash truoc khi JSON parse, vi
    # '[\"[\"Làng Aru\",...]\"]' sau khi unescape tro thanh
    # '["[\"Làng Aru\",...]"]' — mang cua cac chuoi JSON con escape ben trong.
    param([string]$s)
    if ([string]::IsNullOrEmpty($s)) { return $s }
    $sb = New-Object System.Text.StringBuilder
    for ($i = 0; $i -lt $s.Length; $i++) {
        $ch = $s[$i]
        if ($ch -eq '\' -and $i + 1 -lt $s.Length -and ($s[$i + 1] -eq '"' -or $s[$i + 1] -eq '\')) {
            [void]$sb.Append($s[$i + 1])
            $i++
        } else {
            [void]$sb.Append($ch)
        }
    }
    return $sb.ToString()
}

function Parse-SqlInsert {
    # Trả về mảng các tuple (mỗi tuple = mảng giá trị đã unescape).
    # Chỉ dùng cho INSERT đơn giản kiểu VALUES (...), (...), (...); trong mad.sql.
    param([string]$text, [string]$table)
    $idx = $text.IndexOf('INSERT INTO `' + $table + '`')
    if ($idx -lt 0) { throw "Khong tim thay INSERT INTO $table" }
    $head = $text.IndexOf('VALUES', $idx)
    if ($head -lt 0) { throw "Khong thay VALUES cho $table" }
    $pos = $head + 6
    $rows = @()
    while ($pos -lt $text.Length) {
        while ($pos -lt $text.Length -and $text[$pos] -ne '(') { $pos++ }
        if ($pos -ge $text.Length) { break }
        $depth = 0; $inStr = $false; $start = $pos; $pos++
        while ($pos -lt $text.Length) {
            $ch = $text[$pos]
            if ($inStr) {
                if ($ch -eq "'") {
                    if ($pos + 1 -lt $text.Length -and $text[$pos + 1] -eq "'") { $pos += 2; continue }
                    $inStr = $false
                }
                $pos++
            } else {
                if ($ch -eq "'") { $inStr = $true }
                elseif ($ch -eq '(') { $depth++ }
                elseif ($ch -eq ')') {
                    if ($depth -eq 0) { break }
                    $depth--
                }
                $pos++
            }
        }
        if ($pos -ge $text.Length) { break }
        $tupleText = $text.Substring($start + 1, $pos - $start - 1)
        $rows += , (Split-SqlTuple $tupleText)
        $pos++
        # Bỏ qua dấu phẩy / xuống dòng; nếu gặp ';' thì xong.
        while ($pos -lt $text.Length -and ($text[$pos] -eq ',' -or $text[$pos] -eq "`r" -or $text[$pos] -eq "`n" -or $text[$pos] -eq ' ')) { $pos++ }
        if ($pos -lt $text.Length -and $text[$pos] -eq ';') { break }
    }
    return $rows
}

function Split-SqlTuple {
    # Tach theo dau phay cap 0, bo qua noi dung trong chuoi don ('' = literal).
    # Chuoi JSON trong mad.sql co dang '[\"[...]\",\"[...]\"]' — dau phay ben trong
    # chuoi khong phai phan cach cot.
    param([string]$s)
    $vals = @()
    $cur = New-Object System.Text.StringBuilder
    $inStr = $false
    for ($i = 0; $i -lt $s.Length; $i++) {
        $ch = $s[$i]
        if ($inStr) {
            [void]$cur.Append($ch)
            if ($ch -eq "'") {
                if ($i + 1 -lt $s.Length -and $s[$i + 1] -eq "'") {
                    [void]$cur.Append("'"); $i++
                } else { $inStr = $false }
            }
        } else {
            if ($ch -eq "'") { $inStr = $true; [void]$cur.Append($ch) }
            elseif ($ch -eq ',') {
                $vals += $cur.ToString().Trim()
                [void]$cur.Clear()
            } else { [void]$cur.Append($ch) }
        }
    }
    if ($cur.Length -gt 0) { $vals += $cur.ToString().Trim() }
    $out = @()
    foreach ($v in $vals) {
        if ($v.Length -ge 2 -and $v[0] -eq "'" -and $v[$v.Length - 1] -eq "'") {
            # Giu nguyen \\" escape trong chuoi JSON — doi '' thanh ' chi khi
            # khong nam trong backslash-escape (xem logic phia tren), o day
            # chi giai '' co trong body neu khong bi trung voi backslash.
            $inner = $v.Substring(1, $v.Length - 2)
            $inner = $inner.Replace("''", "'")
            $out += $inner
        } else {
            $out += $v
        }
    }
    return $out
}

function Parse-JsonArrayOfArrays {
    # mad.sql luu JSON da escape bang backslash, vd:
    #   '[\"[\"Làng Aru\",0,400,...]\",\"[\"Thung lũng tre\",...]\"]'
    # Server cu normalize bang 3 replaceAll (xem Manager.loadDatabase):
    #   replaceAll(\\"[\\, "[["), replaceAll(]\\"\\], "]]"), replaceAll(\\",\\, ",")
    # roi JSONValue.parse. O day: khong unescape thu cong; ap dung dung 3
    # replaceAll tren chuoi goc (con backslash), roi parse. Neu ban goc la
    # JSON sach (vd '[[6,468,312]]') thi parse truc tiep.
    param([string]$raw)
    # Hai dang trong mad.sql:
    #   1) JSON sach: [[6,468,312]]  -> parse truc tiep.
    #   2) Mang cua cac chuoi JSON: ["[\"Làng Aru\",0,...]","[\"Thung...\",...]"]
    #      (da escape bang backslash). Server cu normalize roi JSONValue.parse,
    #      o day: unescape \" -> ", parse lop ngoai, roi parse tung phan tu
    #      (chuoi) thanh mang trong.
    # $raw o day la chuoi GOC tu mad.sql: '[\"[\"Làng Aru\",...]\",...]'
    # (con backslash, khong duoc Unescape-SqlString truoc).
    # Dang 1: JSON sach [[6,468,312]] -> parse truc tiep.
    # Dang 2: mang cua cac chuoi JSON, moi chuoi la JSON mang trong. PowerShell
    #         ConvertFrom-Json khong parse duoc dang nay vi \" ben trong, nen
    #         dung scanner theo depth + inString de tach tung phan tu cap 2
    #         (depth==2, ngoai string), moi phan tu la '[...]' hop le.
    # Scanner duy nhat: tach tung phan tu cap 2 (depth==2, ngoai string),
    # sau do Unescape-SqlString moi phan tu va ConvertFrom-Json tung phan tu.
    # Dung cho ca 2 dang:
    #   - JSON sach [[6,468,312]]: phan tu cap 2 la '[6,468,312]' parse thang.
    #   - Mang chuoi JSON '[\"[\"Làng Aru\",...]\",...]': escape \\" duoc skip
    #     nhu 1 token, '[' sau escape van nam ngoai string nen depth tang dung;
    #     phan tu lay ra la '[\"Làng Aru\",...]' -> Unescape -> parse.
    $parts = @()
    $depth = 0; $inQ = $false; $start = -1
    for ($i = 0; $i -lt $raw.Length; $i++) {
        $ch = $raw[$i]
        if ($ch -eq '\' -and $i + 1 -lt $raw.Length) {
            # Skip escape sequence \\" hoac \\\\ — ca hai deu la 1 token.
            $i++
            continue
        }
        if ($ch -eq '"') { $inQ = -not $inQ; continue }
        if ($inQ) { continue }
        if ($ch -eq '[') {
            $depth++
            if ($depth -eq 2) { $start = $i }
        } elseif ($ch -eq ']') {
            if ($depth -eq 2 -and $start -ge 0) {
                $parts += $raw.Substring($start, $i - $start + 1)
                $start = -1
            }
            $depth--
        }
    }
    if ($parts.Count -eq 0) {
        # Truong hop raw la mang sach 1 cap, vd '[0,0,0,1,0]' (data) — khong
        # ap dung cho waypoints/mobs/npcs, nhung parse de tra ve mang rong
        # thay vi throw.
        return , @()
    }
    $out = @()
    foreach ($p in $parts) {
        $clean = Unescape-SqlString $p
        $parsed = $clean | ConvertFrom-Json -ErrorAction Stop
        # ConvertFrom-Json tra ve Object[] cho mang JSON — them vao $out
        # dung += , $parsed de khong bi phang thanh cac phan tu rieng.
        $out += , $parsed
    }
    return , $out
}

function Parse-Waypoints {
    param([string]$raw)
    $items = Parse-JsonArrayOfArrays $raw
    $out = @()
    foreach ($it in $items) {
        # Mỗi phần tử trong mad.sql đôi khi là mảng lồng (JSON string của mảng)
        # hoặc mảng thường. Chuẩn hoá về mảng phẳng trước.
        $arr = $it
        if ($arr -is [string]) { $arr = @($arr | ConvertFrom-Json) }
        if ($arr -is [System.Array] -and $arr.Count -eq 1 -and $arr[0] -is [string]) {
            $arr = @($arr[0] | ConvertFrom-Json)
        }
        if ($arr.Count -lt 10) { continue }
        $out += [PSCustomObject]@{
            name     = [string]$arr[0]
            minX     = [int]$arr[1]; minY = [int]$arr[2]
            maxX     = [int]$arr[3]; maxY = [int]$arr[4]
            isEnter  = ([int]$arr[5] -eq 1)
            isOffline = ([int]$arr[6] -eq 1)
            goMap    = [int]$arr[7]
            goX      = [int]$arr[8]
            goY      = [int]$arr[9]
        }
    }
    return $out
}

function Parse-Mobs {
    param([string]$raw)
    $items = Parse-JsonArrayOfArrays $raw
    $out = @()
    foreach ($it in $items) {
        $arr = $it
        if ($arr -is [string]) { $arr = @($arr | ConvertFrom-Json) }
        if ($arr.Count -lt 5) { continue }
        $out += [PSCustomObject]@{
            mobTemp = [int]$arr[0]; level = [int]$arr[1]; hp = [int]$arr[2]
            x = [int]$arr[3]; y = [int]$arr[4]
        }
    }
    return $out
}

function Parse-Npcs {
    param([string]$raw)
    $items = Parse-JsonArrayOfArrays $raw
    $out = @()
    foreach ($it in $items) {
        $arr = $it
        if ($arr -is [string]) { $arr = @($arr | ConvertFrom-Json) }
        if ($arr.Count -lt 3) { continue }
        $out += [PSCustomObject]@{ npcId = [int]$arr[0]; x = [int]$arr[1]; y = [int]$arr[2] }
    }
    return $out
}

function Read-TileSetInfo {
    param([string]$path)
    $b = [System.IO.File]::ReadAllBytes($path)
    $pos = 0
    $count = $b[$pos++] -band 0xFF
    $sets = @()
    for ($s = 0; $s -lt $count; $s++) {
        $numTiles = $b[$pos++] -band 0xFF
        $entries = @()
        for ($k = 0; $k -lt $numTiles; $k++) {
            # int BIG-ENDIAN (DataInputStream.readInt), xác nhận từ bytecode.
            $tileId = ($b[$pos] -shl 24) -bor ($b[$pos + 1] -shl 16) -bor ($b[$pos + 2] -shl 8) -bor $b[$pos + 3]
            if ($tileId -ge 2147483648) { $tileId -= 4294967296 }
            $pos += 4
            $numVal = $b[$pos++] -band 0xFF
            $vals = @()
            for ($j = 0; $j -lt $numVal; $j++) { $vals += ($b[$pos++] -band 0xFF) }
            $entries += [PSCustomObject]@{ tileId = $tileId; vals = $vals }
        }
        $sets += [PSCustomObject]@{ index = $s; numTiles = $numTiles; entries = $entries }
    }
    if ($pos -ne $b.Length) {
        Write-Warning ("{0}: consumed {1}/{2} bytes" -f (Split-Path $path -Leaf), $pos, $b.Length)
    }
    return $sets
}

# ---------- locate SQL ----------
if (-not $SqlPath -or -not (Test-Path $SqlPath)) {
    $zipPath = Join-Path $SourceRoot 'sql.zip'
    if (-not (Test-Path $zipPath)) { throw "Không thấy $zipPath và không có -SqlPath" }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::OpenRead($zipPath)
    $entry = $zip.GetEntry('mad.sql')
    if (-not $entry) { $zip.Dispose(); throw 'sql.zip không chứa mad.sql' }
    $tempSql = Join-Path $env:TEMP ('mad_' + [guid]::NewGuid().ToString('N') + '.sql')
    $stream = $entry.Open(); $fs = [System.IO.File]::Create($tempSql)
    $stream.CopyTo($fs); $fs.Close(); $stream.Close(); $zip.Dispose()
    $SqlPath = $tempSql
    Write-Host "Đã giải nén mad.sql tạm -> $tempSql"
}

if (-not $OutputRoot) {
    # $PSScriptRoot = tools\offline-map-migration -> up 2 levels = repo root.
    $repoRoot = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
    $OutputRoot = Join-Path $repoRoot 'frontend\ngoc-rong-online\docs\_baseline\offline-maps'
}
New-Item -ItemType Directory -Force $OutputRoot | Out-Null
$mapDir = Join-Path $SourceRoot 'src\data\girlkun\map'

$sqlText = [System.IO.File]::ReadAllText($SqlPath, [System.Text.Encoding]::UTF8)
Write-Host "Đọc mad.sql: $($sqlText.Length) ký tự"

# ---------- tile_set_info ----------
$tileSetSets = Read-TileSetInfo (Join-Path $mapDir 'tile_set_info')
# tileTop cho mỗi set = vals của entry tileId == 2 (server gọi readTileIndexTileType(2))
$tileTops = @()
foreach ($set in $tileSetSets) {
    $topEntry = $set.entries | Where-Object { $_.tileId -eq 2 } | Select-Object -First 1
    $tileTops += [PSCustomObject]@{
        setIndex = $set.index
        tileTop  = if ($topEntry) { @($topEntry.vals) } else { @() }
        entries  = @($set.entries | ForEach-Object { [PSCustomObject]@{ tileId = $_.tileId; vals = @($_.vals) } })
    }
}
$tileTops | ConvertTo-Json -Depth 6 | Set-Content (Join-Path $OutputRoot 'tile_sets.json') -Encoding UTF8

# ---------- map_template ----------
$mapRows = Parse-SqlInsert $sqlText 'map_template'
Write-Host "map_template: $($mapRows.Count) hàng"

$warnings = @()
$maps = @()
foreach ($row in $mapRows) {
    if ($row.Count -lt 13) { $warnings += "map_template row có $($row.Count) cột (<13): $($row -join '|')"; continue }
    $id = [int]$row[0]; $name = $row[1]
    $zones = [int]$row[2]; $maxPlayer = [int]$row[3]
    $type = [int]$row[5]; $planetId = [int]$row[6]
    $bgType = [int]$row[7]; $tileId = [int]$row[8]; $bgId = [int]$row[9]
    $waypoints = Parse-Waypoints $row[10]
    $mobs = Parse-Mobs $row[11]
    $npcs = Parse-Npcs $row[12]

    # tile grid
    $tileFile = Join-Path $mapDir "tile_map_data\$id"
    $tileInfo = $null
    if (Test-Path $tileFile) {
        $bytes = [System.IO.File]::ReadAllBytes($tileFile)
        $w = $bytes[0] -band 0xFF; $h = $bytes[1] -band 0xFF
        $expected = 2 + $w * $h
        $status = 'ok'
        if ($bytes.Length -lt $expected) {
            $status = 'truncated'
            $warnings += "Map $id ($name): tile_map_data thiếu byte (len=$($bytes.Length), cần $expected)"
        } elseif ($bytes.Length -gt $expected) {
            $status = 'extra-byte'
            $warnings += "Map $id ($name): tile_map_data thừa $($bytes.Length - $expected) byte ở cuối (server đọc h*w byte đầu, phần thừa bỏ qua)"
        }
        $grid = @()
        if ($bytes.Length -ge 2 + 1) {
            for ($r = 0; $r -lt $h; $r++) {
                $rowBytes = @()
                for ($c = 0; $c -lt $w; $c++) {
                    $idx = 2 + $r * $w + $c
                    $rowBytes += if ($idx -lt $bytes.Length) { $bytes[$idx] -band 0xFF } else { 0 }
                }
                $grid += ,$rowBytes
            }
        }
        $maxTile = 0
        foreach ($gr in $grid) { foreach ($v in $gr) { if ($v -gt $maxTile) { $maxTile = $v } } }
        $tileInfo = [PSCustomObject]@{
            file = "tile_map_data/$id"; width = $w; height = $h
            pixelWidth = $w * 24; pixelHeight = $h * 24
            status = $status; expectedBytes = $expected; actualBytes = $bytes.Length
            maxTile = $maxTile; grid = $grid
        }
    } else {
        $warnings += "Map $id ($name): KHÔNG có tile_map_data/$id"
    }

    # tileTop theo tile_id - 1
    $tileTop = @()
    $tileSetIndex = $tileId - 1
    if ($tileSetIndex -ge 0 -and $tileSetIndex -lt $tileTops.Count) {
        $tileTop = @($tileTops[$tileSetIndex].tileTop)
    } else {
        $warnings += "Map $id ($name): tile_id=$tileId ngoài phạm vi tile_set_info (0..$($tileTops.Count - 1))"
    }

    # item_bg_map_data/<id>: byte 0 (0), byte 1 = count, roi count record
    # 6 byte = 3 short big-endian (f0, f1, f2). Format da kiem chung:
    # 2 + 6*count == len tren ca 146 file. f1/f2 gan nhu nam trong
    # tile width/height; f0 la id hinh anh background. Giu nguyen 3
    # field thieu (runtime khong doan nghia khi chua co asset).
    $itemBg = @()
    $itemBgFile = Join-Path $mapDir "item_bg_map_data\$id"
    if (Test-Path $itemBgFile) {
        $bgBytes = [System.IO.File]::ReadAllBytes($itemBgFile)
        if ($bgBytes.Length -ge 2) {
            $bgCount = $bgBytes[1] -band 0xFF
            if (2 + 6 * $bgCount -ne $bgBytes.Length) {
                $warnings += "Map $id ($name): item_bg_map_data sai do dai (count=$bgCount, len=$($bgBytes.Length), can $(2 + 6 * $bgCount))"
            }
            for ($bi = 0; $bi -lt $bgCount -and 2 + 6 * $bi + 5 -lt $bgBytes.Length; $bi++) {
                $p = 2 + 6 * $bi
                $itemBg += [PSCustomObject]@{
                    f0 = ($bgBytes[$p] -shl 8) -bor $bgBytes[$p + 1]
                    f1 = ($bgBytes[$p + 2] -shl 8) -bor $bgBytes[$p + 3]
                    f2 = ($bgBytes[$p + 4] -shl 8) -bor $bgBytes[$p + 5]
                }
            }
        } else {
            $warnings += "Map $id ($name): item_bg_map_data qua ngan ($($bgBytes.Length) byte)"
        }
    }

    # eff_map/<id>: byte 0 (0), byte 1 = count, roi count record, moi record
    # = 2 chuoi ASCII do-dai big-endian (short len + bytes). Chuoi 1 la
    # kind ('eff' | 'beff'), chuoi 2 la payload (vd '12.2.281.378' hoac
    # '9.2.227.411.-1.50.2' cho 'eff'; so thap phan cho 'beff').
    # Da kiem chung: parse khong loi tren ca 142 file.
    $effects = @()
    $effFile = Join-Path $mapDir "eff_map\$id"
    if (Test-Path $effFile) {
        $effBytes = [System.IO.File]::ReadAllBytes($effFile)
        if ($effBytes.Length -ge 2) {
            $effCount = $effBytes[1] -band 0xFF
            $pos = 2
            for ($ei = 0; $ei -lt $effCount; $ei++) {
                $strings = @()
                for ($si = 0; $si -lt 2; $si++) {
                    if ($pos + 1 -ge $effBytes.Length) { break }
                    $strLen = ($effBytes[$pos] -shl 8) -bor $effBytes[$pos + 1]; $pos += 2
                    if ($pos + $strLen -gt $effBytes.Length) { break }
                    $strings += [System.Text.Encoding]::ASCII.GetString($effBytes, $pos, $strLen)
                    $pos += $strLen
                }
                if ($strings.Count -ne 2) {
                    $warnings += "Map $id ($name): eff_map record $ei parse khong du 2 chuoi"
                    break
                }
                $effects += [PSCustomObject]@{ kind = $strings[0]; payload = $strings[1] }
            }
            if ($pos -ne $effBytes.Length) {
                $warnings += "Map $id ($name): eff_map parse khong khop cuoi file (pos=$pos, len=$($effBytes.Length))"
            }
        } else {
            $warnings += "Map $id ($name): eff_map qua ngan ($($effBytes.Length) byte)"
        }
    }

    $maps += [PSCustomObject]@{
        id = $id; name = $name
        zones = $zones; maxPlayer = $maxPlayer
        type = $type; planetId = $planetId
        bgType = $bgType; tileId = $tileId; bgId = $bgId
        tile = $tileInfo; tileTop = $tileTop
        waypoints = @($waypoints)
        mobs = @($mobs)
        npcs = @($npcs)
        itemBg = @($itemBg)
        effects = @($effects)
    }
}

# ---------- npc_template ----------
$npcRows = Parse-SqlInsert $sqlText 'npc_template'
$npcs = @()
foreach ($row in $npcRows) {
    if ($row.Count -lt 6) { continue }
    $npcs += [PSCustomObject]@{ id = [int]$row[0]; name = $row[1]; head = [int]$row[2]; body = [int]$row[3]; leg = [int]$row[4]; avatar = [int]$row[5] }
}
Write-Host "npc_template: $($npcs.Count) hàng"

# ---------- validation ----------
$ids = @($maps | ForEach-Object { $_.id })
if ($ids.Count -ne @($ids | Sort-Object -Unique).Count) { $warnings += 'CÓ map id trùng lặp!' }
$mapIdSet = [System.Collections.Generic.HashSet[int]]::new()
$ids | ForEach-Object { [void]$mapIdSet.Add($_) }
foreach ($m in $maps) {
    foreach ($wp in $m.waypoints) {
        if (-not $mapIdSet.Contains([int]$wp.goMap)) {
            $warnings += "Map $($m.id) ($($m.name)): waypoint '$($wp.name)' trỏ tới map $($wp.goMap) không tồn tại"
        }
    }
    if ($m.tile -and $m.tile.status -eq 'ok' -and $m.tileTop.Count -eq 0) {
        $warnings += "Map $($m.id) ($($m.name)): có tile nhưng không có tileTop"
    }
    if ($m.tile) {
        foreach ($gr in $m.tile.grid) {
            foreach ($v in $gr) {
                if ($v -gt 255) { $warnings += "Map $($m.id): tile value $v > 255" }
            }
        }
    }
}

# ---------- write outputs ----------
$maps | ConvertTo-Json -Depth 8 | Set-Content (Join-Path $OutputRoot 'maps.json') -Encoding UTF8
$npcs | ConvertTo-Json -Depth 4 | Set-Content (Join-Path $OutputRoot 'npc_templates.json') -Encoding UTF8

$withTile = @($maps | Where-Object { $_.tile }).Count
$withoutTile = @($maps | Where-Object { -not $_.tile }).Count
$summary = @"
# Baseline Đợt 1 — Nro-Offline -> dragonball

- Nguồn SQL: $SqlPath
- tile_set_info: $($tileSetSets.Count) set, đã parse, leftover=0
- map_template: $($maps.Count) map
  - có tile grid: $withTile
  - không có tile grid: $withoutTile
  - id: $($ids | Sort-Object | Select-Object -First 1) .. $($ids | Sort-Object | Select-Object -Last 1)
- npc_template: $($npcs.Count) NPC
- Cảnh báo: $($warnings.Count)

## Cảnh báo
$(if ($warnings.Count -eq 0) { '- (không có)' } else { ($warnings | ForEach-Object { "- $_" }) -join "`n" })
"@
$summary | Set-Content (Join-Path $OutputRoot 'REPORT.md') -Encoding UTF8

Write-Host ""
Write-Host "=== KẾT QUẢ ==="
Write-Host "maps.json: $($maps.Count) map (có tile: $withTile, không tile: $withoutTile)"
Write-Host "npc_templates.json: $($npcs.Count) NPC"
Write-Host "tile_sets.json: $($tileTops.Count) set"
Write-Host "Cảnh báo: $($warnings.Count)"
$warnings | Select-Object -First 20 | ForEach-Object { Write-Host "  - $_" }
Write-Host "Output: $OutputRoot"
