package dragonball.game.map;

import java.nio.charset.StandardCharsets;

/**
 * Parse hai file background/effect cua map offline (Dot 4, Convert-BgEffect.ps1
 * copy byte 1:1 tu src/data/girlkun/map).
 *
 * item_bg_map_data/<id>: byte 0 (0), byte 1 = count, roi count record
 * 6 byte = 3 short big-endian (f0, f1, f2). Da kiem chung: 2 + 6*count
 * == file length tren ca 146 file. Nghia cua 3 field chua biet (runtime
 * khong doan; DB giu nguyen f0/f1/f2).
 *
 * eff_map/<id>: byte 0 (0), byte 1 = count, roi count record, moi record
 * = 2 chuoi ASCII do-dai big-endian (short len + bytes). Chuoi 1 = kind
 * ('eff' | 'beff'), chuoi 2 = payload (vd '12.2.281.378' hoac
 * '9.2.227.411.-1.50.2' cho 'eff'; so thap phan cho 'beff'). Da kiem
 * chung parse khop cuoi file tren ca 142 file.
 */
public final class MapEffectData {
    public static final class BgEntry {
        public final int f0, f1, f2;
        BgEntry(int f0, int f1, int f2) { this.f0 = f0; this.f1 = f1; this.f2 = f2; }
    }

    public static final class EffectEntry {
        public final String kind, payload;
        EffectEntry(String kind, String payload) { this.kind = kind; this.payload = payload; }
    }

    private MapEffectData() {}

    private static int shortBe(byte[] b, int pos) {
        return ((b[pos] & 0xFF) << 8) | (b[pos + 1] & 0xFF);
    }

    /** Parse item_bg_<id>.dat. Tra mang rong neu null/thieu; throw neu sai do dai. */
    public static BgEntry[] docItemBg(byte[] raw) {
        if (raw == null || raw.length < 2) return new BgEntry[0];
        int count = raw[1] & 0xFF;
        if (raw.length != 2 + 6 * count) {
            throw new IllegalArgumentException(
                "item_bg sai do dai: count=" + count + " len=" + raw.length);
        }
        BgEntry[] out = new BgEntry[count];
        for (int i = 0; i < count; i++) {
            int p = 2 + 6 * i;
            out[i] = new BgEntry(shortBe(raw, p), shortBe(raw, p + 2), shortBe(raw, p + 4));
        }
        return out;
    }

    /** Parse eff_<id>.dat. Tra mang rong neu null/thieu; throw neu parse khong khop cuoi file. */
    public static EffectEntry[] docEff(byte[] raw) {
        if (raw == null || raw.length < 2) return new EffectEntry[0];
        int count = raw[1] & 0xFF;
        int pos = 2;
        EffectEntry[] out = new EffectEntry[count];
        for (int i = 0; i < count; i++) {
            String[] parts = new String[2];
            for (int s = 0; s < 2; s++) {
                if (pos + 1 >= raw.length) {
                    throw new IllegalArgumentException("eff_map record " + i + " thieu do dai chuoi");
                }
                int len = shortBe(raw, pos);
                pos += 2;
                if (pos + len > raw.length) {
                    throw new IllegalArgumentException("eff_map record " + i + " qua cuoi file");
                }
                parts[s] = new String(raw, pos, len, StandardCharsets.US_ASCII);
                pos += len;
            }
            out[i] = new EffectEntry(parts[0], parts[1]);
        }
        if (pos != raw.length) {
            throw new IllegalArgumentException(
                "eff_map parse khong khop cuoi file: pos=" + pos + " len=" + raw.length);
        }
        return out;
    }
}
