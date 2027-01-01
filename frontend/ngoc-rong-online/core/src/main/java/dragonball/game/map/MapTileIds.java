package dragonball.game.map;

import java.util.Collections;
import java.util.HashMap;
import java.util.Map;

/**
 * mapId -> tileId (tile_id cua map_template trong mad.sql).
 *
 * File sinh tu tools/offline-map-migration/Convert-TileData.ps1 tu
 * docs/_baseline/offline-maps/maps.json. Set index trong tile_set_info
 * = tileId - 1. Map khong co trong bang (vd 153, 182, 200 - khong co
 * trong map_template) tra 0: runtime fallback byte != 0 nhu cu.
 */
public final class MapTileIds {
    private MapTileIds() {}

    private static final Map<Integer, Integer> TILES = build();

    private static Map<Integer, Integer> build() {
        Map<Integer, Integer> m = new HashMap<>();
        m.put(0, 1);
        m.put(1, 1);
        m.put(2, 1);
        m.put(3, 2);
        m.put(4, 2);
        m.put(5, 3);
        m.put(6, 4);
        m.put(7, 5);
        m.put(8, 5);
        m.put(9, 5);
        m.put(10, 6);
        m.put(11, 7);
        m.put(12, 7);
        m.put(13, 8);
        m.put(14, 9);
        m.put(15, 9);
        m.put(16, 9);
        m.put(17, 10);
        m.put(18, 10);
        m.put(19, 11);
        m.put(20, 12);
        m.put(21, 1);
        m.put(22, 5);
        m.put(23, 9);
        m.put(24, 1);
        m.put(25, 5);
        m.put(26, 9);
        m.put(27, 2);
        m.put(28, 2);
        m.put(29, 3);
        m.put(30, 3);
        m.put(31, 7);
        m.put(32, 7);
        m.put(33, 8);
        m.put(34, 8);
        m.put(35, 10);
        m.put(36, 10);
        m.put(37, 12);
        m.put(38, 12);
        m.put(39, 1);
        m.put(40, 5);
        m.put(41, 9);
        m.put(42, 1);
        m.put(43, 5);
        m.put(44, 9);
        m.put(45, 13);
        m.put(46, 13);
        m.put(47, 4);
        m.put(48, 13);
        m.put(49, 14);
        m.put(50, 10);
        m.put(51, 15);
        m.put(52, 9);
        m.put(53, 16);
        m.put(54, 17);
        m.put(55, 17);
        m.put(56, 17);
        m.put(57, 17);
        m.put(58, 16);
        m.put(59, 16);
        m.put(60, 18);
        m.put(61, 18);
        m.put(62, 18);
        m.put(63, 19);
        m.put(64, 19);
        m.put(65, 19);
        m.put(66, 19);
        m.put(67, 19);
        m.put(68, 20);
        m.put(69, 20);
        m.put(70, 20);
        m.put(71, 20);
        m.put(72, 20);
        m.put(73, 21);
        m.put(74, 21);
        m.put(75, 21);
        m.put(76, 21);
        m.put(77, 21);
        m.put(79, 19);
        m.put(80, 19);
        m.put(81, 20);
        m.put(82, 20);
        m.put(83, 21);
        m.put(84, 11);
        m.put(85, 20);
        m.put(86, 6);
        m.put(87, 25);
        m.put(88, 23);
        m.put(89, 3);
        m.put(90, 8);
        m.put(91, 1);
        m.put(92, 22);
        m.put(93, 22);
        m.put(94, 22);
        m.put(96, 22);
        m.put(97, 23);
        m.put(98, 23);
        m.put(99, 23);
        m.put(100, 23);
        m.put(102, 22);
        m.put(103, 23);
        m.put(104, 11);
        m.put(105, 24);
        m.put(106, 24);
        m.put(107, 24);
        m.put(108, 25);
        m.put(109, 25);
        m.put(110, 25);
        m.put(111, 4);
        m.put(112, 26);
        m.put(113, 23);
        m.put(114, 12);
        m.put(115, 12);
        m.put(117, 12);
        m.put(118, 13);
        m.put(119, 12);
        m.put(120, 12);
        m.put(126, 11);
        m.put(127, 12);
        m.put(128, 12);
        m.put(129, 23);
        m.put(131, 27);
        m.put(132, 27);
        m.put(133, 27);
        m.put(135, 28);
        m.put(136, 28);
        m.put(137, 28);
        m.put(138, 28);
        m.put(139, 9);
        m.put(140, 9);
        m.put(141, 14);
        m.put(142, 14);
        m.put(143, 14);
        m.put(144, 12);
        m.put(145, 13);
        m.put(146, 29);
        m.put(147, 29);
        m.put(148, 29);
        m.put(149, 11);
        m.put(151, 12);
        m.put(152, 25);
        m.put(154, 29);
        m.put(155, 30);
        m.put(160, 31);
        m.put(161, 31);
        m.put(162, 31);
        m.put(163, 31);
        m.put(164, 25);
        m.put(173, 28);
        return Collections.unmodifiableMap(m);
    }

    /** tileId 1..31, hoac 0 neu map khong co tileId offline. */
    public static int tileIdFor(int mapId) {
        return TILES.getOrDefault(mapId, 0);
    }
}