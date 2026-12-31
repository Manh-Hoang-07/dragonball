package dragonball.game.monster;
import dragonball.game.monster.MonsterSpriteDef;
import dragonball.game.monster.Monster;

/**
 * Định nghĩa sprite sheet quái lấy từ D:\Source\AnPhong-App\assets\mobs
 * (dữ liệu anim fw/fh/cx/fy/s lấy từ AnPhong-App\data\mob_art.json).
 * File trong assets/quai/<key>/<anim>.png, mỗi anim là 1 hàng sheet.
 * Tọa độ neo theo MobSprite.gd của AnPhong: đi bộ neo ở chân (fy),
 * bay neo ở tâm (cy). Giá trị gốc của sheet đã nhân với scale ở đây.
 */
public final class MonsterSpriteDef {
    public final String key;
    public final int fw;
    public final int fh;
    public final float cx;
    public final float fy;
    public final float cy;
    public final float scale;
    public final boolean fly;
    public final boolean faceLeft;
    public final int idleFrames, runFrames, attackFrames, hitFrames, deathFrames;
    public final float idleRate, runRate, attackRate, hitRate, deathRate;

    private MonsterSpriteDef(String key, int fw, int fh, float cx, float fy, float cy,
                          float scale, boolean fly, boolean faceLeft,
                          int idleFrames, float idleRate,
                          int runFrames, float runRate,
                          int attackFrames, float attackRate,
                          int hitFrames, float hitRate,
                          int deathFrames, float deathRate) {
        this.key = key; this.fw = fw; this.fh = fh;
        this.cx = cx; this.fy = fy; this.cy = cy;
        this.scale = scale; this.fly = fly; this.faceLeft = faceLeft;
        this.idleFrames = idleFrames; this.idleRate = idleRate;
        this.runFrames = runFrames; this.runRate = runRate;
        this.attackFrames = attackFrames; this.attackRate = attackRate;
        this.hitFrames = hitFrames; this.hitRate = hitRate;
        this.deathFrames = deathFrames; this.deathRate = deathRate;
    }

    public static MonsterSpriteDef of(String key) {
        switch (key) {
            case "mushroom":     return new MonsterSpriteDef("mushroom", 164, 94, 82, 92, 0, 0.55f, false, false, 4, 8, 8, 12, 8, 16, 4, 14, 4, 8);
            case "goblin":      return new MonsterSpriteDef("goblin", 180, 96, 88, 94, 0, 0.65f, false, false, 4, 8, 8, 14, 8, 16, 4, 14, 4, 8);
            case "eye":          return new MonsterSpriteDef("eye", 128, 86, 66, 0, 34, 0.6f, true, false, 8, 14, 8, 14, 8, 18, 4, 14, 4, 8);
            case "bat":          return new MonsterSpriteDef("bat", 87, 57, 48, 0, 28, 0.95f, true, false, 11, 16, 11, 16, 11, 22, 3, 14, 4, 8);
            case "hydra":        return new MonsterSpriteDef("hydra", 220, 111, 84, 98, 0, 0.68f, false, false, 8, 9, 8, 12, 10, 14, 6, 12, 10, 10);
            case "beast":        return new MonsterSpriteDef("beast", 252, 197, 113, 190, 0, 0.47f, false, false, 10, 10, 10, 12, 10, 14, 6, 12, 10, 10);
            case "werewolf":     return new MonsterSpriteDef("werewolf", 252, 157, 120, 150, 0, 0.63f, false, false, 4, 5, 3, 9, 4, 10, 3, 10, 4, 6);
            case "dragon":       return new MonsterSpriteDef("dragon", 454, 249, 207, 229, 0, 0.5f, false, false, 8, 8, 8, 10, 8, 12, 6, 12, 8, 8);
            case "rock_golem":   return new MonsterSpriteDef("rock_golem", 295, 270, 96, 253, 0, 0.5867f, false, false, 8, 8, 10, 12, 10, 16, 2, 12, 8, 10);
            case "reaper_boss":  return new MonsterSpriteDef("reaper_boss", 412, 174, 206, 172, 0, 0.7145f, false, false, 8, 10, 8, 12, 10, 16, 3, 12, 10, 10);
            case "ff_slime":     return new MonsterSpriteDef("ff_slime", 292, 93, 146, 92, 0, 0.308f, false, true, 4, 7, 4, 12, 3, 16, 3, 12, 6, 9);
            case "fire_worm":    return new MonsterSpriteDef("fire_worm", 94, 56, 47, 55, 0, 0.978f, false, false, 9, 10, 9, 12, 16, 16, 3, 12, 8, 10);
            case "troll":        return new MonsterSpriteDef("troll", 251, 199, 91, 195, 0, 0.5f, false, false, 4, 5, 3, 8, 4, 10, 3, 10, 4, 6);
            case "imp":          return new MonsterSpriteDef("imp", 92, 70, 46, 66, 0, 0.5625f, false, false, 6, 10, 6, 12, 6, 16, 3, 12, 5, 10);
            case "ff_wolf":      return new MonsterSpriteDef("ff_wolf", 228, 132, 114, 126, 0, 0.376f, false, true, 4, 7, 4, 12, 3, 16, 3, 12, 6, 9);
            case "ff_gnoll":     return new MonsterSpriteDef("ff_gnoll", 284, 162, 142, 154, 0, 0.523f, false, true, 4, 7, 4, 12, 3, 16, 3, 12, 6, 9);
            case "ff_skeleton":  return new MonsterSpriteDef("ff_skeleton", 348, 181, 174, 179, 0, 0.436f, false, true, 4, 7, 4, 12, 3, 16, 3, 12, 6, 9);
            case "ff_bat":       return new MonsterSpriteDef("ff_bat", 150, 147, 75, 0, 58, 0.379f, true, true, 4, 7, 4, 12, 3, 16, 3, 12, 6, 9);
            default:             return null;
        }
    }

    /** Sprite hiển thị thật sau khi nhân scale: chiều rộng/cao 1 frame. */
    public float viewW() { return fw * scale; }
    public float viewH() { return fh * scale; }

    /** Trục neo theo quy ước MobSprite.gd: bay theo cy, đi bộ theo fy. */
    public float neoY() { return fly ? cy * scale : fy * scale; }

    /** Chiều cao toàn sprite (khác neoY cho quái bay). */
    public float caoVe() { return viewH(); }
}
