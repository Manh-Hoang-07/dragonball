# Convert-ItemBgPngs.ps1 — trích item_bg_temp/x1/<id>.png từ src.zip
# sang assets/map/item_bg/<id>.png (x1 = bản 24px gốc, khớp
# KICH_THUOC_O=24; x2/x3/x4 là bản phóng to cho màn hình lớn, không dùng).
# Idempotent: không ghi đè file đã có nội dung đúng trừ khi -Force.

param(
    [string]$SrcZip = "D:\Projects\Sources\Nro-Offline_src\src.zip",
    [string]$Dest = "D:\Projects\Sources\dragonball\frontend\ngoc-rong-online\assets\map\item_bg",
    [switch]$Force
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.IO.Compression.FileSystem
if (-not (Test-Path $SrcZip)) { throw "Không thấy src.zip: $SrcZip" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null

$z = [System.IO.Compression.ZipFile]::OpenRead($SrcZip)
$copied = 0; $unchanged = 0; $missing = 0
try {
    $entries = $z.Entries | Where-Object { $_.FullName -match '^data/girlkun/item_bg_temp/x1/(\d+)\.png$' }
    foreach ($e in $entries) {
        if ($e.FullName -notmatch 'x1/(\d+)\.png$') { continue }
        $id = $matches[1]
        $destFile = Join-Path $Dest "$id.png"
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
Write-Host "item_bg PNGs: copied=$copied unchanged=$unchanged missing=$missing dest=$Dest"
