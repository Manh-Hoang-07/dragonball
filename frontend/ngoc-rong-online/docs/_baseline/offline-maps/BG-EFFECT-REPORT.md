# Bg / Effect data report (Dot 4)

Ngay: 2027-01-01 22:30
Nguon: D:\Projects\Sources\Nro-Offline_src\src\data\girlkun\map
Dich: D:\Projects\Sources\dragonball\frontend\ngoc-rong-online\assets\map\j2me
Force: False

## Tong ket
- Copy moi: 0
- Khong doi: 288
- Giu nguyen vi khac: 0
- Ghi de (-Force): 0
- Thieu: 0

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

