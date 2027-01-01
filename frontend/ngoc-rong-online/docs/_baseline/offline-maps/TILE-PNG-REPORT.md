# TILE-PNG-REPORT (res/x2 -> assets/map/j2me/tile_<tileId>_<value>.png)

Generated: 2027-01-01 22:46:35
Source: D:\Projects\Sources\Nro-Offline_src\src.zip

## Summary

- copied=0 unchanged=826 preserved=0 overwritten=0 missing=0
- badDims (non 48x48): 5 1$40 48x2, 12$35 48x2, 2$36 48x2, 4$20 48x2, 8$44 48x2
- tileId sets: 31 (expected 31)

## Coverage per tileId

- tileId 1 : 40 tiles, range 1..40
- tileId 2 : 36 tiles, range 1..36
- tileId 3 : 54 tiles, range 1..54
- tileId 4 : 20 tiles, range 1..20
- tileId 5 : 38 tiles, range 1..38
- tileId 6 : 33 tiles, range 1..33
- tileId 7 : 33 tiles, range 1..33
- tileId 8 : 44 tiles, range 1..44
- tileId 9 : 26 tiles, range 1..26
- tileId 10 : 29 tiles, range 1..29
- tileId 11 : 23 tiles, range 1..23
- tileId 12 : 35 tiles, range 1..35
- tileId 13 : 4 tiles, range 1..4
- tileId 14 : 6 tiles, range 1..6
- tileId 15 : 11 tiles, range 1..11
- tileId 16 : 8 tiles, range 1..8
- tileId 17 : 36 tiles, range 1..36
- tileId 18 : 23 tiles, range 1..23
- tileId 19 : 28 tiles, range 1..28
- tileId 20 : 38 tiles, range 1..38
- tileId 21 : 18 tiles, range 1..18
- tileId 22 : 17 tiles, range 1..17
- tileId 23 : 23 tiles, range 1..23
- tileId 24 : 22 tiles, range 1..22
- tileId 25 : 22 tiles, range 1..22
- tileId 26 : 8 tiles, range 1..8
- tileId 27 : 16 tiles, range 1..16
- tileId 28 : 35 tiles, range 1..35
- tileId 29 : 37 tiles, range 1..37
- tileId 30 : 30 tiles, range 1..30
- tileId 31 : 33 tiles, range 1..33

## Known gaps (grid values with no PNG in x2/x3/x4)

- tileId 23 value 42: map 88 (Hanh Tinh 4 Sao Den) only; asset missing in all versions.
- tileId 24 value 23: maps 105, 106, 107 (snow maps) only.
- tileId 25 value 23: maps 87, 108, 109, 110, 152, 164 only.
- tileId 27 value 17: maps 131, 132, 133 (Yardart) only.
- Renderer skips missing tiles (transparent), keeps hitbox via tileTop.

## Fallback note

Maps 39/40/41/153/182/200 have no tileId in map_template; they keep
the legacy strip renderer (strip1/5/9/17/29.png) via MapTileJ2me.
Maps 126/145/173 have a tileId but no tile grid in offline data.

