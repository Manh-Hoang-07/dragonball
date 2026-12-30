package com.dang.dragonboy.xu_ly_map;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.TextureRegion;

import java.io.IOException;
import java.io.InputStream;

/**
 * Map dạng tile-grid xuất từ NgocRongOffline (J2ME): file .dat gồm
 * byte 0 = rộng (ô), byte 1 = cao (ô), tiếp theo là 1 byte tile/ô.
 * Mỗi ô 24x24 px; tile được lấy từ strip theo công thức srcY = tile * 24.
 *
 * Hệ tọa độ của file .dat: hàng 0 là hàng TRÊN cùng (thứ tự đọc từ trên
 * xuống dưới), như công thức render kiểm chứng trong _maptest/RenderMaps.cs
 * (dst = r * 24). Vẽ phải lật: hàng r của file vẽ ở y = (soHang - 1 - r) * 24,
 * nếu không cả map lộn ngược (đất nằm ở trên, trời ở dưới).
 *
 * Strip PNG có 1 band cuối thừa: band alpha-0 (hoặc chỉ còn 1px) sau band
 * tile cuối. Số tile thật = số band 24px đầy đủ chứa pixel, còn các tile
 * vượt quá bị bỏ vẽ. Trước đây cacVung được dựng cố định 55 vùng và kiểm tra
 * y + 24 <= height, nên tile 39 của strip1 (cao 937 = 39*24 + 1px) và tile 37
 * của strip29 (cao 889 = 37*24 + 1px) luôn bị bỏ: hàng đất của map 39/153
 * và map 200 vẽ thành nền đen.
 */
public class MapTileJ2me {
    public static final int KICH_THUOC_O = 24;

    private final int mapId;
    private final String tenStrip;

    private int soCot;
    private int soHang;
    private byte[] duLieuO;
    private Texture anhStrip;
    private TextureRegion[] cacVung;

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
    private int demBandCoPixel(Texture strip) {
        try {
            com.badlogic.gdx.graphics.Pixmap pm = null;
            try {
                pm = new com.badlogic.gdx.graphics.Pixmap(
                    Gdx.files.internal("map/j2me/" + tenStrip));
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
        InputStream in = null;
        try {
            in = Gdx.files.internal("map/j2me/map" + mapId + ".dat").read();
            int doDai = in.available();
            byte[] duLieu = new byte[doDai];
            in.read(duLieu);
            soCot = duLieu[0] & 0xFF;
            soHang = duLieu[1] & 0xFF;
            duLieuO = new byte[soCot * soHang];
            System.arraycopy(duLieu, 2, duLieuO, 0, soCot * soHang);
        } catch (IOException e) {
            Gdx.app.error("MapTileJ2me", "Khong doc duoc map " + mapId, e);
        } finally {
            if (in != null) {
                try {
                    in.close();
                } catch (IOException e) {
                    // bo qua
                }
            }
        }

        anhStrip = new Texture(Gdx.files.internal("map/j2me/" + tenStrip));
        // Số tile thật = số band 24px chứa ít nhất 1 pixel, bỏ band alpha-0
        // thừa ở cuối (strip1: 38 band thật trong 937px, strip3: 53 trong
        // 1296px). Đếm trước theo Pixmap, không dùng y + 24 <= height (lỗi
        // làm tile 39/37 biến mất).
        int soTileThuc = demBandCoPixel(anhStrip);
        cacVung = new TextureRegion[soTileThuc];
        for (int i = 0; i < cacVung.length; i++) {
            cacVung[i] = new TextureRegion(anhStrip, 0, i * KICH_THUOC_O, KICH_THUOC_O, KICH_THUOC_O);
        }
        Gdx.app.debug("MapTileJ2me",
            "map " + mapId + " strip " + tenStrip + ": " + soCot + "x" + soHang
                + " soTileThuc=" + soTileThuc + " stripH=" + anhStrip.getHeight());
    }

    public void ve(SpriteBatch batch) {
        if (duLieuO == null || cacVung == null) return;
        for (int r = 0; r < soHang; r++) {
            for (int c = 0; c < soCot; c++) {
                int tile = duLieuO[r * soCot + c] & 0xFF;
                if (tile >= cacVung.length || cacVung[tile] == null) {
                    continue;
                }
                // File .dat lưu hàng 0 ở TRÊN cùng, hệ toạ độ vẽ gốc dưới-trái
                // nên lật dọc. TextureRegion đã flipY sẵn (LibGDX nạp PNG
                // ngược), không lật thêm lần nữa.
                float y = (soHang - 1 - r) * (float) KICH_THUOC_O;
                batch.draw(cacVung[tile], c * (float) KICH_THUOC_O, y);
            }
        }
    }

    /** So tile co ban dung trong file .dat (chi de log/kiem tra). */
    public int soTileThuc() {
        return cacVung == null ? 0 : cacVung.length;
    }

    /**
     * Hitbox đất từ hàng cuối (hàng border): các đoạn liên tiếp của tile
     * border được gom thành 1 HitboxDat cao 24px.
     */
    public void themHitboxDat(MapCoBan map) {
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

    public void dispose() {
        if (anhStrip != null) {
            anhStrip.dispose();
            anhStrip = null;
        }
    }
}
