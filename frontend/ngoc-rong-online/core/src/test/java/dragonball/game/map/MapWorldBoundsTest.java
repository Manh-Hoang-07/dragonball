package dragonball.game.map;

import java.awt.image.BufferedImage;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Paths;
import javax.imageio.ImageIO;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

class MapWorldBoundsTest {
    @Test
    void map39PlatformsRiseFromTheSameAruGround() throws IOException {
        Map39 map39 = new Map39();
        assertEquals(MapLangAru.MAP_WIDTH, map39.getChieuRongMap());
        assertEquals(MapLangAru.MAP_HEIGHT, map39.getChieuCaoMap());

        byte[] data = Files.readAllBytes(Paths.get("..", "assets", "map", "j2me", "map39.dat"));
        int width = data[0] & 0xFF;
        int height = data[1] & 0xFF;
        assertEquals(100, width);
        assertEquals(42, height);
        assertEquals(2 + width * height, data.length);

        for (int column = 0; column < width; column++) {
            int topRow = -1;
            for (int row = 0; row < height; row++) {
                if ((data[2 + row * width + column] & 0xFF) != 0) {
                    topRow = row;
                    break;
                }
            }

            int stepTiles = map39StepTiles(column);
            if (stepTiles == 0) {
                assertEquals(-1, topRow);
                continue;
            }

            assertEquals(35 - stepTiles, topRow);
            assertEquals(MapLangAru.GROUND_SURFACE_Y + stepTiles * 24,
                (height - topRow) * MapTileJ2me.KICH_THUOC_O + 7);
            for (int row = topRow; row < 35; row++) {
                assertNotEquals(0, data[2 + row * width + column] & 0xFF);
            }
            for (int row = 35; row < height; row++) {
                assertEquals(0, data[2 + row * width + column] & 0xFF);
            }
        }
    }

    @Test
    void map39ComposedTerrainHasFilledSurfacesAtItsProfileHeights() throws IOException {
        BufferedImage terrain = ImageIO.read(Paths.get("..", "assets", "map", "traidat",
            "vach_nui_aru", "mapvachnuiaru.png").toFile());
        assertEquals(5088, terrain.getWidth());
        assertEquals(2016, terrain.getHeight());
        assertEquals(0, terrain.getRGB(2544, 540) >>> 24,
            "Map 39 artwork must leave the parallax sky transparent");

        for (int column = 0; column < 100; column++) {
            int topY = 1590 - map39StepTiles(column) * 48;
            int pixelX = 192 + column * 48 + 24;
            assertTrue((terrain.getRGB(pixelX, topY + 24) >>> 24) != 0,
                "Map 39 terrain must be opaque at the top of column " + column);
        }
    }

    private static int map39StepTiles(int column) {
        if (column < 12 || column >= 96) return 0;
        if (column < 16) return 2;
        if (column < 20) return 4;
        if (column < 24) return 6;
        if (column < 28) return 8;
        if (column < 32) return 10;
        if (column < 36) return 8;
        if (column < 40) return 6;
        if (column < 44) return 4;
        if (column < 48) return 2;
        if (column < 52) return 0;
        if (column < 56) return 2;
        if (column < 60) return 4;
        if (column < 64) return 6;
        if (column < 68) return 8;
        if (column < 72) return 10;
        if (column < 76) return 12;
        if (column < 80) return 10;
        if (column < 84) return 8;
        if (column < 88) return 6;
        if (column < 92) return 4;
        return 2;
    }

    @Test
    void imageBasedMapsMatchTileAlignedHalfScaleTerrainCuts() {
        assertMap(new MapBangNamek(), new float[][] {
            {0, 240, 127}, {240, 432, 175}, {672, 336, 223}, {1008, 264, 175}
        });
        assertMap(new MapCaoNguyenXayda(), new float[][] {
            {0, 360, 127}, {360, 408, 175}, {768, 288, 271}, {1056, 216, 175}
        });
        assertMap(new MapDoDongBang(), new float[][] {
            {0, 264, 127}, {264, 384, 175}, {648, 360, 271}, {1008, 264, 175}
        });
        assertMap(new MapDoiHoaCucMoi(), new float[][] {
            {0, 264, 127}, {264, 336, 175}, {600, 312, 223}, {912, 360, 175}
        });
        assertMap(new MapDoiMoTraidat(), new float[][] {
            {0, 264, 127}, {264, 384, 175}, {648, 336, 223}, {984, 288, 175}
        });
        assertMap(new MapDongCua(), new float[][] {
            {0, 216, 127}, {216, 336, 175}, {552, 408, 223}, {960, 312, 175}
        });
        assertMap(new MapRuongLua(), new float[][] {
            {0, 240, 127}, {240, 336, 175}, {576, 360, 223}, {936, 336, 175}
        });
        assertMap(new MapRungXanh(), new float[][] {
            {0, 336, 127}, {336, 480, 175}, {816, 240, 223}, {1056, 216, 175}
        });
        assertMap(new MapSaMacXayda(), new float[][] {
            {0, 312, 127}, {312, 384, 175}, {696, 336, 223}, {1032, 240, 175}
        });
        assertMap(new MapSonDongNamek(), new float[][] {
            {0, 312, 127}, {312, 408, 175}, {720, 312, 271}, {1032, 240, 175}
        });
    }

    private static void assertMap(MapCoBan map, float[][] expectedSegments) {
        map.taiDuLieuMap();
        assertEquals(1272f, map.getChieuRongMap(), 0.001f, map.getClass().getSimpleName());
        assertEquals(1008f, map.getChieuCaoMap(), 0.001f, map.getClass().getSimpleName());
        assertEquals(expectedSegments.length, map.LayDanhSachDat().size(), map.getClass().getSimpleName());

        for (int i = 0; i < expectedSegments.length; i++) {
            HitboxDat actual = map.LayDanhSachDat().get(i);
            float[] expected = expectedSegments[i];
            assertEquals(expected[0], actual.x, 0.001f, map.getClass().getSimpleName());
            assertEquals(expected[1], actual.width, 0.001f, map.getClass().getSimpleName());
            assertEquals(expected[2], actual.y + actual.height, 0.001f, map.getClass().getSimpleName());
            assertEquals(0f, actual.x % 24f, 0.001f, map.getClass().getSimpleName());
            assertEquals(0f, actual.width % 24f, 0.001f, map.getClass().getSimpleName());
        }
    }
}
