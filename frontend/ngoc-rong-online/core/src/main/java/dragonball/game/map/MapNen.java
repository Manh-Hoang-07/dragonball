package dragonball.game.map;

import dragonball.app.Callback;
import dragonball.api.gamedata.GameDataApi;
import dragonball.game.npc.DuLieuOffsetNpc;
import dragonball.game.npc.LoaiNPC;
import dragonball.game.npc.Npc;
import dragonball.game.npc.NpcOffset;
import dragonball.game.npc.NpcTaiAnh;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Lo i map moi, thay the MapCoBan.
 *
 * MapCoBan cu dong thoi la: (1) chuoi hitbox tay cho map thuong,
 * (2) nap NPC legacy npc_bases/npc_spawns, (3) renderer map cu.
 * No khong biet gi ve waypoint offline (map_waypoints) hay NPC offline
 * (map_npcs/map_npc_spawns, chi co head/body/leg/avatar, khong co loai
 * enum hay asset key), nen moi lan them loai du lieu map moi phai sua
 * lai no.
 *
 * MapNen tach ro 3 viec:
 *  - Dia hinh: subclass viet taiDuLieuMap() (hitbox tay hoac tile grid).
 *  - NPC legacy: getNpcsForMap + MapDataCache, giong cu.
 *  - NPC offline: chi them khi ten offline an to map duoc sang asset key
 *    da co thu muc nhanvat/npc/<key> (xem khoaAssetTuTenOffline). Ten
 *    khong map duoc thi bo qua, khong tao NpcTaiAnh loi.
 *  - Waypoint: taiWaypoints() nap map_waypoints; waypointDienRa() chi
 *    tra portal KHONG isOffline (portal isOffline chi den nha 21/22/23,
 *    MapTileScreen khong render duoc map thuong).
 */
public abstract class MapNen {
    protected int mapId;

    public int getMapId() {
        return mapId;
    }

    protected List<HitboxDat> danhSachDat = new ArrayList<>();
    protected List<Npc> danhSachNpc = new ArrayList<>();
    protected Map<String, NpcTaiAnh> npcTaiAnhMap = new HashMap<>();
    protected Map<String, NpcOffset> npcOffsetMap = new HashMap<>();

    private List<MapWaypoint> danhSachWaypoint = new ArrayList<>();
    private boolean daTaiWaypoint;

    /**
     * Chieu cao dung de doi toa do DB (goc tren-trai, y chay xuong)
     * sang he client (goc duoi-trai, y chay len).
     *
     * QUAN TRONG: day la chieu cao cua HE TOA DO DB, khong phai
     * getChieuCaoMap() cua client. Map 1: DB chay 0..456 (soHang 19),
     * trong khi file tile_map_data/1 co 24 hang (576 px) - 5 hang
     * tren cung la "khong gian" cua renderer, DB khong dung. Vi vay
     * yClient = 456 - yDb, khong phai 576 - yDb. Neu dung 576, marker
     * waypoint va NPC bi dich len 120 px so voi nen tile.
     *
     * He so 456 = 19 * 24. Chua ro cong thuc tong quat cho cac map
     * khac (co map DB max_y > 576, vi du 1056, 1200, 1584) nen dung
     * nguong an toan: chi map co tile offline + max_y DB <= 456 thi
     * moi doi; khong du lieu de cham do thi giu nguyen toa do.
     */
    private float chieuCaoHeDoi() {
        if (this instanceof MapTileChung) {
            MapTileChung tileMap = (MapTileChung) this;
            if (tileMap.laMapOffline() && tileMap.getOffline() != null) {
                return tileMap.getOffline().chieuCao();
            }
        }
        return -1f;
    }

    /** y tren (DB) -> y duoi (client): yClient = caoHeDoi - yDb. */
    public static float doiYTuDbSangClient(float yDb, float chieuCaoHeDoi) {
        return chieuCaoHeDoi - yDb;
    }

    /** Chuyen toa do Y DB sang client theo chieu cao grid cua map offline. */
    public static float doiYDbSangClientChoMap(int mapId, float yDb) {
        if (MapTileIds.tileIdFor(mapId) <= 0) return yDb;
        try {
            com.badlogic.gdx.files.FileHandle file =
                com.badlogic.gdx.Gdx.files.internal("map/j2me/map" + mapId + ".dat");
            if (!file.exists()) return yDb;
            byte[] data = file.readBytes();
            if (data.length < 2) return yDb;
            int soHang = data[1] & 0xFF;
            return soHang * (float) MapTileChung.KICH_THUOC_O - yDb;
        } catch (Exception ignored) {
            return yDb;
        }
    }

    /** Doi mot rect (minY,maxY tren DB) sang rect client (minYClient,maxYClient). */
    protected static int[] doiRectTuDbSangClient(int minYDb, int maxYDb, float chieuCaoHeDoi) {
        return new int[]{
            Math.round(chieuCaoHeDoi - maxYDb),
            Math.round(chieuCaoHeDoi - minYDb)
        };
    }

    // Goi cai nay thay vi taiDuLieuMap() truc tiep.
    public void khoiTao(Runnable onHoanThanh) {
        taiDuLieuMap();

        if (!MapLifecycle.shouldLoadServerData(mapId)) {
            onHoanThanh.run();
            return;
        }

        MapDataCache cache = MapDataCache.getInstance();
        if (cache.daCo(mapId)) {
            apDungDuLieuServer(cache.lay(mapId));
            taiNpcOffline(onHoanThanh);
            return;
        }

        GameDataApi.getNpcsForMap(mapId, new Callback<List<NpcServerData>>() {
            @Override
            public void onResult(List<NpcServerData> danhSach) {
                cache.luu(mapId, danhSach);
                apDungDuLieuServer(danhSach);
                taiNpcOffline(onHoanThanh);
            }
        });
    }

    private void taiNpcOffline(Runnable onHoanThanh) {
        if (!MapLifecycle.coDuLieuOffline(mapId)) {
            onHoanThanh.run();
            return;
        }
        GameDataApi.getOfflineNpcsForMap(mapId, new Callback<List<NpcServerData>>() {
            @Override
            public void onResult(List<NpcServerData> danhSach) {
                apDungNpcOffline(danhSach);
                onHoanThanh.run();
            }
        });
    }

    private void apDungDuLieuServer(List<NpcServerData> danhSach) {
        if (danhSach == null) return;
        for (NpcServerData npc : danhSach) {
            if (npc == null || !npc.is_active) continue;
            LoaiNPC loai;
            try {
                loai = LoaiNPC.valueOf(npc.loai_npc);
            } catch (Exception e) {
                com.badlogic.gdx.Gdx.app.error("MapNen",
                    "Bo qua NPC '" + npc.ten_npc + "' o map " + mapId
                        + ": loai_npc khong hop le '" + npc.loai_npc + "'");
                continue;
            }
            if (npc.ten_npc == null || npc.ten_npc.isEmpty()) {
                com.badlogic.gdx.Gdx.app.error("MapNen",
                    "Bo qua NPC o map " + mapId + " tai (" + npc.x + ", " + npc.y
                        + "): ten_npc rong (template id " + npc.npc_base_id + ")");
                continue;
            }
            themNpc(npc.ten_npc, loai, npc.x, npc.y);
        }
    }

    private void apDungNpcOffline(List<NpcServerData> danhSach) {
        if (danhSach == null) return;
        for (NpcServerData npc : danhSach) {
            if (npc == null || !npc.is_active) continue;
            if (npc.ten_npc == null || npc.ten_npc.isEmpty()) continue;
            // Dot D: NPC offline ve theo head/body/leg/avatar cua
            // npc_template (NpcOfflineRenderer + icon/x1), khong can
            // asset key nhanvat/npc/<key>. Neu ca 4 part deu thieu
            // (template chua trich duoc) thi bo qua thay vi tao
            // NpcTaiAnh loi.
            if (npc.head <= 0 && npc.body <= 0 && npc.leg <= 0 && npc.avatar <= 0) {
                continue;
            }
            LoaiNPC loai;
            try {
                loai = LoaiNPC.valueOf(npc.loai_npc);
            } catch (Exception e) {
                loai = LoaiNPC.NGUOI;
            }
            // Tranh trung voi NPC legacy (cung ten hien thi).
            boolean daCo = false;
            for (Npc n : danhSachNpc) {
                if (n.getTen() != null && n.getTen().equals(npc.ten_npc)) {
                    daCo = true;
                    break;
                }
            }
            if (daCo) continue;
            // npc.y tu map_npc_spawns la toa do tren-trai (DB); client
            // dung duoi-trai nen doi theo chieu cao grid cua map offline.
            // Map strip/khong co grid giu nguyen toa do DB.
            float caoHeDoi = chieuCaoHeDoi();
            float yClient = caoHeDoi > 0f ? doiYTuDbSangClient(npc.y, caoHeDoi) : npc.y;
            danhSachNpc.add(new Npc(npc.ten_npc, loai, npc.x, yClient,
                    npc.head, npc.body, npc.leg, npc.avatar));
        }
    }

    /** Nap waypoint offline (map_waypoints) mot lan, de MapTileScreen dung. */
    public void taiWaypoints(Runnable onHoanThanh) {
        if (daTaiWaypoint) {
            onHoanThanh.run();
            return;
        }
        GameDataApi.getWaypointsForMap(mapId, new Callback<List<MapWaypoint>>() {
            @Override
            public void onResult(List<MapWaypoint> danhSach) {
                // DB luu y goc tren-trai (min_y la mep tren), client dung
                // goc duoi-trai. Doi ngay tai day: sau nay
                // getDanhSachWaypoint/waypointDienRa/veKhungQuaMap deu
                // thay rect da chuyen doi, khong can tinh lai o tung noi.
                // Moi map offline co tile grid duoc doi theo cung mot cong
                // thuc: yClient = chieuCaoGrid - yDb.
                float caoHeDoi = chieuCaoHeDoi();
                List<MapWaypoint> doi = new ArrayList<>();
                if (danhSach != null) {
                    for (MapWaypoint wp : danhSach) {
                        if (wp == null) continue;
                        if (caoHeDoi > 0f) {
                            int[] rect = doiRectTuDbSangClient(wp.minY, wp.maxY, caoHeDoi);
                            doi.add(new MapWaypoint(
                                wp.mapId, wp.name, wp.minX, rect[0], wp.maxX, rect[1],
                                wp.isEnter, wp.isOffline, wp.goMap,
                                wp.goX, wp.goY));
                        } else {
                            doi.add(wp);
                        }
                    }
                }
                danhSachWaypoint = doi;
                daTaiWaypoint = true;
                onHoanThanh.run();
            }
        });
    }

    public List<MapWaypoint> getDanhSachWaypoint() {
        return danhSachWaypoint;
    }

    /**
     * Portal dien ra tai (x, y) hoac null. Bo qua isOffline: chu nay
     * chi la cong vao nha offline 21/22/23, MapTileScreen khong mo
     * duoc map do.
     */
    public MapWaypoint waypointDienRa(float x, float y) {
        for (MapWaypoint wp : danhSachWaypoint) {
            // Mọi waypoint đều di chuyển: MapTileChung có sẵn cho mọi
            // mapId (offline tile + fallback strip), kể cả portal
            // isOffline như 39->21 / 40->22 / 41->23. Lọc isOffline cũ
            // khiến 3 lối vào nhà không bao giờ kích hoạt.
            if (wp != null && wp.chua(x, y)) {
                return wp;
            }
        }
        return null;
    }

    public List<HitboxDat> LayDanhSachDat() {
        return danhSachDat;
    }

    public List<Npc> LayDanhSachNpc() {
        return danhSachNpc;
    }

    public void capNhatNpc() {
        for (int i = danhSachNpc.size() - 1; i >= 0; i--) {
            if (danhSachNpc.get(i).isDaHuy()) {
                danhSachNpc.remove(i);
            }
        }
    }

    public NpcTaiAnh getNpcTaiAnh(String ten) {
        return npcTaiAnhMap.get(ten);
    }

    public Map<String, NpcTaiAnh> getNpcTaiAnhMap() {
        return npcTaiAnhMap;
    }

    public NpcOffset getNpcOffset(String ten) {
        return npcOffsetMap.get(ten);
    }

    public void themNpc(String tenNpc, LoaiNPC loainpc, float x, float y) {
        Npc npc = new Npc(tenNpc, loainpc, x, y);
        danhSachNpc.add(npc);
        if (loainpc == LoaiNPC.NGUOI) {
            npcOffsetMap.put(tenNpc, DuLieuOffsetNpc.get(tenNpc));
        }
        npcTaiAnhMap.put(tenNpc, new NpcTaiAnh(tenNpc, loainpc));
    }

    public abstract void taiDuLieuMap();

    public float getChieuRongMap() {
        return 1020f;
    }

    public float getChieuCaoMap() {
        return 610f;
    }
}
