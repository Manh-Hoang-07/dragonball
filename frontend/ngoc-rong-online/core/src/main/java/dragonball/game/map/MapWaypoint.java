package dragonball.game.map;

/**
 * Waypoint offline (Dot 5): map_waypoints tu map_template.waypoints.
 * Khi player dung trong rect (minX,minY)-(maxX,maxY) thi chuyen sang
 * goMap tai (goX,goY). isOffline=1: portal chi dung cho map offline
 * (nha 21/22/23) — runtime nay KHONG diem qua; khong co asset de ve.
 */
public class MapWaypoint {
    public final int mapId;
    public final String name;
    public final int minX;
    public final int minY;
    public final int maxX;
    public final int maxY;
    public final boolean isEnter;
    public final boolean isOffline;
    public final int goMap;
    public final int goX;
    public final int goY;

    public MapWaypoint(int mapId, String name, int minX, int minY, int maxX, int maxY,
                       boolean isEnter, boolean isOffline, int goMap, int goX, int goY) {
        this.mapId = mapId;
        this.name = name;
        this.minX = minX;
        this.minY = minY;
        this.maxX = maxX;
        this.maxY = maxY;
        this.isEnter = isEnter;
        this.isOffline = isOffline;
        this.goMap = goMap;
        this.goX = goX;
        this.goY = goY;
    }

    /** True khi (x, y) nam trong rect cua waypoint (mep giong SQL). */
    public boolean chua(float x, float y) {
        return x >= minX && x <= maxX && y >= minY && y <= maxY;
    }

    /** Portal offline chi nhan biet, khong di chuyen player. */
    public boolean laOffline() {
        return isOffline;
    }
}
