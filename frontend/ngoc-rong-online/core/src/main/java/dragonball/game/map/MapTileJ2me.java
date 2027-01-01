package dragonball.game.map;
import dragonball.game.map.MapCoBan;
import dragonball.game.map.HitboxDat;
import dragonball.game.map.MapTileJ2me;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.TextureRegion;

import java.io.IOException;
import java.io.InputStream;

/**
 * Map dạng tile-grid xuất từ NgocRongOffline (J2ME): file .dat gồm
 * byte 0 = rộng (ô), byte 1 = cao (ô), tiếp theo là 1 byte tile/ô.
 * Mỗi ô 24x24 px; ô được vẽ từ strip theo band = tile - 1.
 *
 * Cơ chế gốc (đã đọc từ bytecode x/x2qg): vòng vẽ lấy
 * tile = grid[x][y] - 1, tile == -1 (tức byte 0) là trời trong suốt,
 * không vẽ gì. Trường hợp strip là 1 ảnh duy nhất thì srcY = band * 24.
 * Vậy byte 0 không phải tile 0, mà là "không có tile". Trước đây code
 * dùng srcY = tile * 24 và vẽ cả byte 0 thành band 0, nên mọi ô trời
 * đều bị tô bằng band đầu của strip, và tile cao nhất (39/38/26/54...)
 * vượt quá band thật (38/37/25/53) bị bỏ -> hàng đất biên biến mất.
 * Bản sửa: cacVung[i] vẫn là band i (i = 0..soTileThuc-1), ve() tra
 * cacVung[tile - 1] và bỏ qua tile == 0.
 *
 * Hệ tọa độ của file .dat: hàng 0 là hàng TRÊN cùng (thứ tự đọc từ trên
 * xuống dưới), như công thức render kiểm chứng trong _maptest/RenderMaps.cs
 * (dst = r * 24). Vẽ phải lật: hàng r của file vẽ ở y = (soHang - 1 - r) * 24,
 * nếu không cả map lộn ngược (đất nằm ở trên, trời ở dưới).
 *
 * Strip PNG có 1 band cuối thừa: band alpha-0 (hoặc chỉ còn 1px) sau band
 * tile cuối. Số tile thật = số band 24px đầy đủ chứa pixel, còn các tile
 * vượt quá bị bỏ vẽ. Đếm theo Pixmap (không dùng y + 24 <= height), vì
 * strip1 cao 937 = 39*24 + 1px và strip29 cao 889 = 37*24 + 1px: kiểm
 * tra y + 24 <= height sẽ làm mất band cuối thật.
 *
 * Layer nuoc tuy chon (map<id>_water.dat) cung luu grid tile, duoc ve
 * truoc nen dat va khong tao hitbox.
 */
public class MapTileJ2me {
    public static final int KICH_THUOC_O = 24;

    private final int mapId;
    private final String tenStrip;

    private int soCot;
    private int soHang;
    private byte[] duLieuO;
    private byte[] duLieuNuoc;
    private Texture anhStrip;
    private Texture anhStripNuoc;
    private TextureRegion[] cacVung;
    private TextureRegion[] cacVungNuoc;
    private MapEffectData.EffectEntry[] cacEffect;
    private MapEffectData.BgEntry[] cacItemBg;

    public MapTileJ2me(int mapId, String tenStrip) {
        this.mapId = mapId;
        this.tenStrip = tenStrip;
    }

    /**
     * Đếm số band 24px liên tiếp từ trên xuống có ít nhất 1 pixel (alpha > 0).
     * Band alpha-0 (hoặc dở dang 1px) ở cuối là "đệm" của strip, không phải tile.
     * Dùng Pixmap đọc thẳng từ file để tránh Texture.getHeight() bỏ qua 1px dư
     * như trước đây.
     */
    private int demBandCoPixel(String tenFileStrip, Texture strip) {
        try {
            com.badlogic.gdx.graphics.Pixmap pm = null;
            try {
                pm = new com.badlogic.gdx.graphics.Pixmap(
                    Gdx.files.internal("map/j2me/" + tenFileStrip));
                int soBand = pm.getHeight() / KICH_THUOC_O;
                int soThuc = 0;
                for (int i = 0; i < soBand; i++) {
                    int y0 = i * KICH_THUOC_O;
                    boolean coPixel = false;
                    for (int y = y0; y < y0 + KICH_THUOC_O && y < pm.getHeight() && !coPixel; y++) {
                        for (int x = 0; x < pm.getWidth(); x++) {
                            if ((pm.getPixel(x, y) & 0xFF000000) != 0) {
                                coPixel = true;
                                break;
                            }
                        }
                    }
                    if (coPixel) soThuc = i + 1;
                }
                return Math.max(0, soThuc);
            } finally {
                if (pm != null) pm.dispose();
            }
        } catch (Exception e) {
            Gdx.app.error("MapTileJ2me", "demBandCoPixel that bai, fallback height/24", e);
            return Math.max(0, strip.getHeight() / KICH_THUOC_O);
        }
    }


    public void tai() {
        try {
            // Validate qua TileGrid.docGrid (w/h > 0, len >= 2 + w*h, chi
            // lay w*h byte dau) thay vi tin available()/copy mo. File do
            // Convert-TileData.ps1 sinh tu tile_map_data offline.
            byte[] raw = Gdx.files.internal("map/j2me/map" + mapId + ".dat").readBytes();
            int[] grid = TileGrid.docGrid(raw);
            soCot = TileGrid.soCot(raw);
            soHang = TileGrid.soHang(raw);
            duLieuO = new byte[soCot * soHang];
            for (int i = 0; i < grid.length; i++) {
                duLieuO[i] = (byte) grid[i];
            }
        } catch (Exception e) {
            Gdx.app.error("MapTileJ2me", "Khong doc duoc map " + mapId, e);
            soCot = 0;
            soHang = 0;
            duLieuO = null;
        }

        anhStrip = new Texture(Gdx.files.internal("map/j2me/" + tenStrip));
        // Số tile thật = số band 24px chứa ít nhất 1 pixel, bỏ band alpha-0
        // thừa ở cuối (strip1: 38 band thật trong 937px, strip3: 53 trong
        // 1296px). Đếm trước theo Pixmap, không dùng y + 24 <= height (lỗi
        // làm tile 39/37 biến mất).
        cacVung = taoVung(tenStrip, anhStrip);
        cacVungNuoc = cacVung;
        napLayerNuoc();
        napBgVaEffect();
        Gdx.app.debug("MapTileJ2me",
            "map " + mapId + " strip " + tenStrip + ": " + soCot + "x" + soHang
                + " soTileThuc=" + cacVung.length + " stripH=" + anhStrip.getHeight());
    }

    /**
     * Tai eff_<id>.dat / item_bg_<id>.dat (Dot 4, copy byte 1:1 tu
     * item_bg_map_data / eff_map). File thieu hoac loi -> bo qua, map
     * van ve binh thuong. item_bg hien chi luu (chua render: chua co
     * asset background tuong ung); eff_map ve sau terrain.
     */
    private void napBgVaEffect() {
        cacEffect = new MapEffectData.EffectEntry[0];
        cacItemBg = new MapEffectData.BgEntry[0];
        try {
            com.badlogic.gdx.files.FileHandle eff =
                Gdx.files.internal("map/j2me/eff_" + mapId + ".dat");
            if (eff.exists()) {
                cacEffect = MapEffectData.docEff(eff.readBytes());
            }
        } catch (Exception e) {
            Gdx.app.error("MapTileJ2me", "Khong doc duoc eff_" + mapId + ".dat", e);
            cacEffect = new MapEffectData.EffectEntry[0];
        }
        try {
            com.badlogic.gdx.files.FileHandle bg =
                Gdx.files.internal("map/j2me/item_bg_" + mapId + ".dat");
            if (bg.exists()) {
                cacItemBg = MapEffectData.docItemBg(bg.readBytes());
            }
        } catch (Exception e) {
            Gdx.app.error("MapTileJ2me", "Khong doc duoc item_bg_" + mapId + ".dat", e);
            cacItemBg = new MapEffectData.BgEntry[0];
        }
    }

    public MapEffectData.EffectEntry[] cacEffect() {
        return cacEffect == null ? new MapEffectData.EffectEntry[0] : cacEffect;
    }

    public MapEffectData.BgEntry[] cacItemBg() {
        return cacItemBg == null ? new MapEffectData.BgEntry[0] : cacItemBg;
    }

    private TextureRegion[] taoVung(String tenFileStrip, Texture strip) {
        int soTileThuc = demBandCoPixel(tenFileStrip, strip);
        TextureRegion[] vung = new TextureRegion[soTileThuc];
        for (int i = 0; i < vung.length; i++) {
            vung[i] = new TextureRegion(strip, 0, i * KICH_THUOC_O, KICH_THUOC_O, KICH_THUOC_O);
        }
        return vung;
    }

    public void ve(SpriteBatch batch) {
        if (duLieuO == null || cacVung == null) return;
        veLayer(batch, duLieuNuoc, cacVungNuoc);
        veLayer(batch, duLieuO, cacVung);
        veEffect(batch);
    }

    /**
     * Vẽ hiệu ứng eff_map sau terrain (Dot 4). Chỉ các record 'eff' có
     * đủ 4 số (kind.layer.x.y) mới vẽ được: marker 4x4 px tại (x, y).
     * 'beff' và payload dài hơn (5-9 số) chưa có định nghĩa render, bỏ
     * qua thay vì đoán. Không có asset hiệu ứng nên marker này chỉ để
     * kiểm chứng vị trí khi smoke test.
     */
    private static TextureRegion pixelTrang;

    private void veEffect(SpriteBatch batch) {
        if (cacEffect == null || cacEffect.length == 0) return;
        if (pixelTrang == null) {
            com.badlogic.gdx.graphics.Pixmap pm =
                new com.badlogic.gdx.graphics.Pixmap(1, 1,
                    com.badlogic.gdx.graphics.Pixmap.Format.RGBA8888);
            pm.setColor(1f, 1f, 1f, 1f);
            pm.fill();
            pixelTrang = new TextureRegion(new Texture(pm));
            pm.dispose();
        }
        com.badlogic.gdx.graphics.Color mauCu = batch.getColor();
        batch.setColor(1f, 1f, 1f, 0.35f);
        for (MapEffectData.EffectEntry e : cacEffect) {
            if (!"eff".equals(e.kind)) continue;
            String[] parts = e.payload.split("\\.");
            if (parts.length != 4) continue;
            try {
                float x = Integer.parseInt(parts[2]);
                float y = Integer.parseInt(parts[3]);
                batch.draw(pixelTrang, x, y, 4f, 4f);
            } catch (Exception ignored) {
                // payload không phải số -> bỏ qua
            }
        }
        batch.setColor(mauCu);
    }

    /**
     * Water is visual-only: its tile grid is rendered before terrain and is
     * deliberately excluded from terrain hitboxes.
     */
    private void napLayerNuoc() {
        duLieuNuoc = null;
        String path = "map/j2me/map" + mapId + "_water.dat";
        com.badlogic.gdx.files.FileHandle file = Gdx.files.internal(path);
        if (!file.exists()) return;

        byte[] data = file.readBytes();
        if (data.length < 2) {
            Gdx.app.error("MapTileJ2me", "Layer nuoc map " + mapId + " qua ngan");
            return;
        }
        int width = data[0] & 0xFF;
        int height = data[1] & 0xFF;
        if (width != soCot || height != soHang || data.length != 2 + width * height) {
            Gdx.app.error("MapTileJ2me", "Layer nuoc map " + mapId + " sai kich thuoc");
            return;
        }
        duLieuNuoc = new byte[width * height];
        System.arraycopy(data, 2, duLieuNuoc, 0, duLieuNuoc.length);
        if (mapId == 200) {
            // Strip29 is icy terrain; map200's liquid uses the water tiles from strip5.
            String tenFileStripNuoc = "strip5.png";
            anhStripNuoc = new Texture(Gdx.files.internal("map/j2me/" + tenFileStripNuoc));
            cacVungNuoc = taoVung(tenFileStripNuoc, anhStripNuoc);
        }
    }

    private void veLayer(SpriteBatch batch, byte[] layer, TextureRegion[] cacVungLayer) {
        if (layer == null) return;
        for (int r = 0; r < soHang; r++) {
            for (int c = 0; c < soCot; c++) {
                int tile = layer[r * soCot + c] & 0xFF;
                // Byte 0 = trời trong suốt (gốc: tile = grid - 1, -1 thì
                // không vẽ). Tile >= 1 vẽ band tile - 1.
                if (tile == 0) {
                    continue;
                }
                int band = tile - 1;
                if (cacVungLayer == null || band >= cacVungLayer.length || cacVungLayer[band] == null) {
                    continue;
                }
                // File .dat lưu hàng 0 ở TRÊN cùng, hệ toạ độ vẽ gốc dưới-trái
                // nên lật dọc. TextureRegion đã flipY sẵn (LibGDX nạp PNG
                // ngược), không lật thêm lần nữa.
                float y = (soHang - 1 - r) * (float) KICH_THUOC_O + yOffset();
                batch.draw(cacVungLayer[band], c * (float) KICH_THUOC_O, y);
            }
        }
    }

    /** So tile co ban dung trong file .dat (chi de log/kiem tra). */
    public int soTileThuc() {
        return cacVung == null ? 0 : cacVung.length;
    }

    /**
     * Hitbox đất cho map dạng lưới (# đất đặc, = bục một chiều) — theo
     * cơ chế lưới của AnPhong-App: một ô là đất khi nó thuộc vùng đặc
     * liên tục từ trên xuống, bục là ô đứng được nhưng nhảy xuyên từ dưới.
     *
     * - Đất `#`: byte .dat ở ô đó != 0 và mọi ô phía dưới cùng cột cũng
     *   != 0 (lớp đặc liền mạch, không có lỗ trời giữa). Các ô # của
     *   một cột được gom thành 1 HitboxDat đầy chiều cao của vùng đặc
     *   đó, nên tường/bậc có va chạm ngang và đứng được trên mặt.
     * - Bục `=`: đọc từ map<id>_buc.dat (byte0 = số run; mỗi run:
     *   row, cot bat dau, so o). Run được gom thành 1 HitboxDat cao 1 ô
     *   và đánh dấu motChieu: chỉ va chạm khi rơi xuống từ trên
     *   (vaChamTuTren), không chặn ngang và không đè đầu từ dưới.
     *
     * LƯU Ý: ô bục `=` cũng có byte != 0 trong .dat (để vẽ), nên
     * themHitboxDat phải LOẠI các run bục khỏi vòng gom đất đặc,
     * nếu không nhân vật bị chặn ngang bởi bục và không nhảy xuyên
     * được từ dưới lên (giống lỗi cũ khi chỉ dùng hàng border).
     *
     * Hệ tọa độ: hàng r của file ở y = (soHang - 1 - r) * 24, khớp ve().
     * Map cũ không có layer đất liền mạch thì dùng hitbox hàng cuối.
     */
    public void themHitboxDat(MapCoBan map) {
        if (!coLayerDatLienManh()) {
            themHitboxHangCuoi(map);
            return;
        }
        boolean[][] laBuc = napBucMotChieu(map);
        for (int c = 0; c < soCot; c++) {
            int r = 0;
            while (r < soHang) {
                if (!laDat(r, c) || laBuc[r][c]) {
                    r++;
                    continue;
                }
                int rTop = r;
                while (r < soHang && laDat(r, c) && !laBuc[r][c]) r++;
                float y = (soHang - r) * (float) KICH_THUOC_O + yOffset();
                float h = (r - rTop) * (float) KICH_THUOC_O;
                map.LayDanhSachDat().add(new HitboxDat(
                    c * (float) KICH_THUOC_O, y,
                    (float) KICH_THUOC_O, h));
            }
        }
    }

    private boolean laDat(int r, int c) {
        return (duLieuO[r * soCot + c] & 0xFF) != 0;
    }

    /** Map mới có ít nhất một cột đặc liền mạch đến hàng cuối. */
    private boolean coLayerDatLienManh() {
        for (int c = 0; c < soCot; c++) {
            int r = soHang - 1;
            while (r >= 0 && laDat(r, c)) r--;
            if (r < soHang - 1 && r > 0) return true;
        }
        return false;
    }

    /**
     * Đọc map<id>_buc.dat, thêm hitbox một chiều cho mỗi run bục,
     * và trả về bảng laBuc[r][c] để themHitboxDat loại ô bục khỏi
     * vòng gom đất đặc.
     */
    private boolean[][] napBucMotChieu(MapCoBan map) {
        boolean[][] laBuc = new boolean[soHang][soCot];
        InputStream in = null;
        try {
            in = Gdx.files.internal("map/j2me/map" + mapId + "_buc.dat").read();
            int doDai = in.available();
            if (doDai < 1) return laBuc;
            byte[] d = new byte[doDai];
            in.read(d);
            int soRun = d[0] & 0xFF;
            for (int i = 0; i < soRun && 1 + i * 3 + 2 < doDai; i++) {
                int row = d[1 + i * 3] & 0xFF;
                int c0 = d[2 + i * 3] & 0xFF;
                int len = d[3 + i * 3] & 0xFF;
                if (row < 0 || row >= soHang || c0 < 0 || c0 + len > soCot) continue;
                for (int c = c0; c < c0 + len; c++) laBuc[row][c] = true;
                float y = (soHang - 1 - row) * (float) KICH_THUOC_O + yOffset();
                HitboxDat buc = new HitboxDat(
                    c0 * (float) KICH_THUOC_O, y,
                    len * (float) KICH_THUOC_O, (float) KICH_THUOC_O);
                buc.motChieu = true;
                map.LayDanhSachDat().add(buc);
            }
        } catch (IOException e) {
            Gdx.app.error("MapTileJ2me", "Khong doc duoc map" + mapId + "_buc.dat", e);
        } finally {
            if (in != null) {
                try { in.close(); } catch (IOException ignored) {}
            }
        }
        return laBuc;
    }

    /** Fallback cho map cũ (map182): hitbox hàng cuối như trước. */
    private void themHitboxHangCuoi(MapCoBan map) {
        int hangCuoi = soHang - 1;
        int c = 0;
        while (c < soCot) {
            if (!laTileBorder(hangCuoi, c)) {
                c++;
                continue;
            }
            int batDau = c;
            while (c < soCot && laTileBorder(hangCuoi, c)) {
                c++;
            }
            map.LayDanhSachDat().add(new HitboxDat(
                batDau * (float) KICH_THUOC_O, 0f,
                (c - batDau) * (float) KICH_THUOC_O, (float) KICH_THUOC_O));
        }
    }

    private boolean laTileBorder(int r, int c) {
        return duLieuO[r * soCot + c] == tileBorder();
    }

    private byte tileBorder() {
        return duLieuO[(soHang - 1) * soCot];
    }

    public float chieuRong() {
        return soCot * (float) KICH_THUOC_O;
    }

    public float chieuCao() {
        return soHang * (float) KICH_THUOC_O;
    }

    /**
     * Toa do Y (the gioi, goc duoi-trai) cua MAT DAT tren cung cua cot cho
     * truoc, de dat trang tri (cay, nha...) dung tren dat thay vi bay
     * lung lung. Cot khong co dat thi tra -1.
     */
    public float yMatDatTaiCot(int cot) {
        if (duLieuO == null || cot < 0 || cot >= soCot) return -1f;
        // Ưu tiên tileTop (đầu tiên theo cột, từ trên xuống): đúng "mặt
        // đất" của tile set (entry tileId == 2 trong tile_set_info).
        // Không có tileId (map 153, 182, 200...) hoặc cột không có ô
        // tileTop thì fallback ô != 0 như cũ, giữ hành vi Map39.
        int tileId = MapTileIds.tileIdFor(mapId);
        boolean[] tileTop = tileId > 0 ? TileTopData.lay(tileId) : null;
        if (tileTop != null && tileTop.length > 0) {
            for (int r = 0; r < soHang; r++) {
                int tile = duLieuO[r * soCot + cot] & 0xFF;
                if (tile >= 0 && tile < 256 && tileTop[tile]) {
                    return (soHang - r) * (float) KICH_THUOC_O + yOffset();
                }
            }
        }
        for (int r = 0; r < soHang; r++) {
            if (laDat(r, cot)) {
                return (soHang - r) * (float) KICH_THUOC_O + yOffset();
            }
        }
        return mapId == 39 ? MapTileChung.GROUND_SURFACE_Y : -1f;
    }

    /** Cot co tile nuoc trang tri thi khong dat cay/nha len (tranh trong giua ho). */
    public boolean coNuocTaiCot(int cot) {
        if (duLieuNuoc == null || cot < 0 || cot >= soCot) return false;
        for (int r = 0; r < soHang; r++) {
            if ((duLieuNuoc[r * soCot + cot] & 0xFF) != 0) return true;
        }
        return false;
    }

    private float yOffset() {
        // Map 39's profile rows align to the shared Aru ground height.
        return mapId == 39 ? 7f : 0f;
    }

    public void dispose() {
        if (anhStrip != null) {
            anhStrip.dispose();
            anhStrip = null;
        }
        if (anhStripNuoc != null) {
            anhStripNuoc.dispose();
            anhStripNuoc = null;
        }
    }
}
