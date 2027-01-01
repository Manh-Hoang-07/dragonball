package dragonball.game.map;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

class MapEffectDataTest {
    @Test
    void readsItemBgRecordsAsBigEndianShorts() {
        // count=2, record (0,42,12), (189,39,6)
        byte[] raw = new byte[] { 0, 2, 0, 0, 0, 42, 0, 12, 0, (byte) 189, 0, 39, 0, 6 };
        MapEffectData.BgEntry[] out = MapEffectData.docItemBg(raw);
        assertEquals(2, out.length);
        assertEquals(0, out[0].f0);
        assertEquals(42, out[0].f1);
        assertEquals(12, out[0].f2);
        assertEquals(189, out[1].f0);
        assertEquals(39, out[1].f1);
        assertEquals(6, out[1].f2);
    }

    @Test
    void rejectsItemBgWithWrongLength() {
        assertThrows(IllegalArgumentException.class,
            () -> MapEffectData.docItemBg(new byte[] { 0, 2, 0, 0, 0, 42, 0, 12 }));
    }

    @Test
    void readsEffRecordsAsTwoLengthPrefixedStrings() {
        // count=1: "eff" (len 3), "12.2.281.378" (len 12)
        byte[] payload = "12.2.281.378".getBytes();
        byte[] raw = new byte[2 + 2 + 3 + 2 + payload.length];
        raw[1] = 1;
        raw[2] = 0; raw[3] = 3;
        raw[4] = 'e'; raw[5] = 'f'; raw[6] = 'f';
        raw[7] = 0; raw[8] = 12;
        System.arraycopy(payload, 0, raw, 9, payload.length);
        MapEffectData.EffectEntry[] out = MapEffectData.docEff(raw);
        assertEquals(1, out.length);
        assertEquals("eff", out[0].kind);
        assertEquals("12.2.281.378", out[0].payload);
    }

    @Test
    void rejectsEffWithTrailingBytes() {
        byte[] raw = new byte[] { 0, 0, 99 }; // count=0 nhưng còn 1 byte thừa
        assertThrows(IllegalArgumentException.class, () -> MapEffectData.docEff(raw));
    }

    @Test
    void emptyFilesReturnEmptyArrays() {
        assertArrayEquals(new MapEffectData.BgEntry[0], MapEffectData.docItemBg(new byte[] { 0, 0 }));
        assertArrayEquals(new MapEffectData.EffectEntry[0], MapEffectData.docEff(new byte[] { 0, 0 }));
        assertArrayEquals(new MapEffectData.BgEntry[0], MapEffectData.docItemBg(null));
        assertArrayEquals(new MapEffectData.EffectEntry[0], MapEffectData.docEff(null));
    }
}
