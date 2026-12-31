Add-Type -AssemblyName System.Drawing
$base = 'D:\Source\Dragonball\frontend\ngoc-rong-online\assets\map'
$items = @(
  @{ Path = "$base\traidat\doi_hoacuc_moi\mapdoi_hoacuc_moi.png"; Label = '1001 Doi Hoa Cuc Moi (traidat)' },
  @{ Path = "$base\traidat\rung_xanh\maprung_xanh.png"; Label = '1002 Rung Xanh (traidat)' },
  @{ Path = "$base\traidat\doi_mo_traidat\mapdoi_mo_traidat.png"; Label = '1007 Doi Mo Trai Dat' },
  @{ Path = "$base\traidat\ruong_lua\mapruong_lua.png"; Label = '1008 Ruong Lua (traidat)' },
  @{ Path = "$base\xayda\dong_cua\mapdong_cua.png"; Label = '1003 Dong Cua (xayda)' },
  @{ Path = "$base\xayda\cao_nguyen_xayda\mapcao_nguyen_xayda.png"; Label = '1004 Cao Nguyen Xayda' },
  @{ Path = "$base\xayda\sa_mac_xayda\mapsa_mac_xayda.png"; Label = '1009 Sa Mac Xayda' },
  @{ Path = "$base\namek\bang_namek\mapbang_namek.png"; Label = '1005 Bang Namek' },
  @{ Path = "$base\namek\son_dong_namek\mapson_dong_namek.png"; Label = '1006 Son Dong Namek' },
  @{ Path = "$base\namek\do_dong_bang\mapdo_dong_bang.png"; Label = '1010 Do Dong Bang (namek)' }
)
$cellW = 512; $cellH = 430; $labelH = 26
$cols = 5; $rows = 2
$sheet = New-Object System.Drawing.Bitmap ($cellW * $cols), ($cellH * $rows)
$g = [System.Drawing.Graphics]::FromImage($sheet)
$g.Clear([System.Drawing.Color]::FromArgb(32, 32, 32))
$g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
$g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::HighQuality
$font = New-Object System.Drawing.Font('Segoe UI', 13, [System.Drawing.FontStyle]::Bold)
$brush = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::White)
for ($i = 0; $i -lt $items.Count; $i++) {
  $col = $i % $cols; $row = [int]($i / $cols)
  $x = $col * $cellW; $y = $row * $cellH
  $bmp = New-Object System.Drawing.Bitmap $items[$i].Path
  $g.DrawImage($bmp, $x, $y + $labelH, $cellW, $cellH - $labelH)
  $bmp.Dispose()
  $g.DrawString($items[$i].Label, $font, $brush, $x + 6, $y + 5)
}
$g.Dispose(); $font.Dispose(); $brush.Dispose()
$out = 'D:\Source\Dragonball\_maptest\10map_moi_contact.png'
$sheet.Save($out)
$sheet.Dispose()
Write-Host "Saved $out"
