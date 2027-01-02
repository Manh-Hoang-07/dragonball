package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.file.Files;
import java.nio.file.Paths;

class MapTileOfflineTest {

    @Test
    void map0SourceHeaderMatchesTargetGrid() throws Exception {
        // Dot 1: assets/map/j2me giu NGUYEN byte tu Nro-Offline
        // (src/data/girlkun/map/tile_map_data). NRO ghi thua 1 byte o cuoi
        // map 0 (1251 thay vi 1250): parser doc h*w byte dau va bo phan
        // thua, nen grid van dung. Test khang dinh header + grid du, va
        // chi cho phep 0..1 byte thua (khong dung ban da chuan hoa).
        byte[] target = Files.readAllBytes(Paths.get(
            "..", "assets", "map", "j2me", "map0.dat"));
        assertEquals(52, target[0] & 0xFF);
        assertEquals(24, target[1] & 0xFF);
        int expectedGridBytes = 2 + 52 * 24;
        assertTrue(target.length >= expectedGridBytes
            && target.length <= expectedGridBytes + 1,
            "map0.dat phai co du header+grid, chi duoc thua toi da 1 byte nhu NRO: "
                + target.length);
    }

    // Grid 4x3 (hang 0 = tren cung): hang dat = [1, 2, 0, 3]
    private static int[] grid() {
        return new int[]{
            0, 0, 0, 0,
            0, 1, 2, 0,
            1, 2, 0, 3
        };
    }

    @Test
    void yMatDatSuDungTileTopTruoc() {
        MapTileOffline m = new MapTileOffline(0); // tileId 1
        // TileTopData can Gdx.files (headless) -> dung logic qua bo sung:
        // tai() that se nap tile_top_1.dat; o day kiem tra soTileThuc
        // khong phu thuoc tileTop (chi doc grid).
        // Grid chua duoc nap khi khong co Gdx, nen do laDat qua yMatDat
        // fallback: nap bang du lieu de (chua tileTop) thi tra -1.
        assertEquals(-1f, m.yMatDatTaiCot(0), 0.001f);
        assertEquals(-1f, m.yMatDatTaiCot(99), 0.001f);
    }

    @Test
    void laDatTheoTileTopSet() {
        boolean[] set = TileGrid.tileTopSet(new int[]{1, 2, 3, 4, 5, 6, 18, 31, 32, 33, 34, 39});
        assertTrue(TileGrid.laTileTop(39, set));
        assertTrue(TileGrid.laTileTop(1, set));
        assertFalse(TileGrid.laTileTop(7, set));
        assertFalse(TileGrid.laTileTop(0, set));
    }

    @Test
    void tileIdMappingKhopOffline() {
        assertEquals(1, MapTileIds.tileIdFor(0));
        assertEquals(29, MapTileIds.tileIdFor(147));
        assertEquals(0, MapTileIds.tileIdFor(39));
        assertEquals(0, MapTileIds.tileIdFor(40));
        assertEquals(0, MapTileIds.tileIdFor(41));
        assertEquals(1, MapTileIds.tileIdFor(153));
        assertEquals(0, MapTileIds.tileIdFor(182));
        assertEquals(29, MapTileIds.tileIdFor(200));
        assertEquals(0, MapTileIds.tileIdFor(999));
    }

    // Grid mo phong map 0: cot 0 va cot 3 la cot bien toan tileTop 39
    // (tu hang 0 den hang 3), cot giua co tileTop o hang 2 (tile 1).
    // soCot=4, soHang=4. tileTop = {1, 39}.
    private static int[] gridBien() {
        return new int[]{
            39, 0, 0, 39,
            39, 0, 0, 39,
            39, 1, 1, 39,
            39, 0, 0, 39
        };
    }

    private static boolean[] topBien() {
        return TileGrid.tileTopSet(new int[]{1, 39});
    }

    @Test
    void cotKeBenLoaiCotBienToanTileTop() {
        // Cot bien doi sang cot ke ben; cot giua khong doi.
        assertEquals(1, MapTileOffline.cotKeBen(0, 4));
        assertEquals(2, MapTileOffline.cotKeBen(3, 4));
        assertEquals(1, MapTileOffline.cotKeBen(1, 4));
        assertEquals(2, MapTileOffline.cotKeBen(2, 4));
        assertEquals(0, MapTileOffline.cotKeBen(0, 1));
        assertEquals(-1, MapTileOffline.cotKeBen(-1, 4));
    }

    @Test
    void yMatDatTaiCotKhongLayTranCotBien() {
        // Cot 0/3 toan tileTop tu hang 0: neu lay cot that thi y=96
        // (tran map). Qua cotKeBen, cot 0 -> cot 1 (tileTop hang 2)
        // nen y = (4-2)*24 = 48. Cung gia tri voi cot 1/2.
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), MapTileOffline.cotKeBen(0, 4)), 0.001f);
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), MapTileOffline.cotKeBen(3, 4)), 0.001f);
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), 1), 0.001f);
        // Cot khong hop le / grid null van tra -1.
        assertEquals(-1f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), 9), 0.001f);
        assertEquals(-1f, MapTileOffline.tinhYMatDatTaiCot(
            null, 4, 4, topBien(), 1), 0.001f);
    }

    @Test
    void itemBgNeoDinhTaiF2x24() {
        // f2 la toa do DINH cua asset (px, he duoi-trai), khong phai
        // hang tile: tren toan bo 3330 entry co tileTop, f2*24 chi
        // la mat dat dau tien cua cot o 97 entry. Render offline map
        // 0: variant C (neo dinh) la duy nhat dung — cay/thap dung
        // tren mat dat, khong lọt xuong duoi; neo day vao mat dat
        // dau tien hoac neo day o f2*24 deu lam trang tri lọt/dui
        // vao mat dat. Y ve = f2*24 - hAnh; x canh giua cot f1.
        assertEquals(432f, MapItemBgRenderer.yVe(18, 0), 0.001f);
        assertEquals(288f, MapItemBgRenderer.yVe(12, 0), 0.001f);
        assertEquals(288f - 125f, MapItemBgRenderer.yVe(12, 125), 0.001f);
        assertEquals(504f - 95f, MapItemBgRenderer.yVe(21, 95), 0.001f);
        // x: f1*24 + 12 - w/2
        assertEquals(42f * 24 + 12 - 121f / 2f, MapItemBgRenderer.xVe(42, 121), 0.001f);
        assertEquals(1f * 24 + 12 - 72f / 2f, MapItemBgRenderer.xVe(1, 72), 0.001f);
    }

    @Test
    void yMatDatTaiCotVanDungChoSpawnVaHitbox() {
        // yMatDatTaiCot giu nguyen cho spawn/hitbox: cot 1/2 tileTop
        // hang 2 -> y=48; cot bien qua cotKeBen cung cho 48.
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), 1), 0.001f);
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), 2), 0.001f);
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), MapTileOffline.cotKeBen(0, 4)), 0.001f);
        assertEquals(48f, MapTileOffline.tinhYMatDatTaiCot(
            gridBien(), 4, 4, topBien(), MapTileOffline.cotKeBen(3, 4)), 0.001f);
    }

    @Test
    void demTileTopBangSoPhanTuTrongSet() {
        // MapTileOffline demTileTop chi dung de log; kiem tra bang
        // tileTopSet cua set 1 (12 gia tri) qua TileGrid.
        boolean[] set = TileGrid.tileTopSet(new int[]{1, 2, 3, 4, 5, 6, 18, 31, 32, 33, 34, 39});
        int n = 0;
        for (boolean b : set) if (b) n++;
        assertEquals(12, n);
    }
}
