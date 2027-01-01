package dragonball.game.monster;
import dragonball.game.monster.MonsterSpriteDef;
import dragonball.game.monster.Monster;
import dragonball.realtime.client.GoRealtimeTransport;
import dragonball.game.map.MapTileChung;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.BitmapFont;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.TextureRegion;
import com.badlogic.gdx.graphics.Pixmap;
import com.badlogic.gdx.graphics.Texture.TextureFilter;
import org.json.JSONObject;

import java.util.HashMap;
import java.util.Map;

/**
 * Quái server-authoritative: toàn bộ HP, vị trí, chết/hồi sinh do
 * game-service (Go) quyết định, client chỉ nhận snapshot/update qua
 * GoRealtimeTransport và vẽ lại. Không tự tính dame ở client.
 */
public class Monster {
    public String id;
    public int baseId;
    public String name;
    public String mapId;
    public float x, y;
    public float spawnX, spawnY;
    public float hp, maxHp;
    public int level;
    public int exp;
    public boolean isBoss;
    public boolean alive;
    public String sprite;
    /** Offline local-only: dao huong quanh spawnX (TYPE=1 di bo). */
    public boolean offlineDiChuyen = false;
    private float offlineHuong = 1f;
    private float offlineGoc = 0f;
    public int respawnLeft;
    public long serverTime;

    private float lastX = Float.NaN;
    private boolean flipX;

    // Vị trí render interpolate giữa các update server (10Hz), tránh nhảy hình.
    private float renderX = Float.NaN;
    private float renderY = Float.NaN;
    private boolean firstUpdate = true;

    // Hiệu ứng trúng đòn: sáng đỏ 120ms + giật lùi theo hướng xa player.
    // hitT đếm ngược trong ve() theo deltaTime thật của render thread,
    // không dùng System.currentTimeMillis() (WS thread ghi, render thread
    // đọc, mốc giờ không đồng nhất dễ làm flash giật/bỏ khung).
    private float hitT = 0f;

    // Trạng thái animation sheet (chỉ client): anim hiện tại + thời gian.
    private String animHienTai = "idle";
    private float thoiGianAnim = 0f;
    // Đang di chuyển theo lerp vị trí (ngưỡng như MobSprite.gd: >3px).
    private boolean dangDiChuyen = false;

    // Số dame bay lên khi bị đánh (ghi từ WS thread, vẽ ở render thread).
    final java.util.List<Floater> floaters =
        new java.util.concurrent.CopyOnWriteArrayList<>();

    static final class Floater {
        final float x, y, value;
        final int exp;
        final boolean killed;
        final boolean doDan; // true: quái đánh player (màu đỏ), false: player đánh quái (vàng)
        final long born = System.currentTimeMillis();

        Floater(float x, float y, float value, int exp, boolean killed, boolean doDan) {
            this.x = x; this.y = y; this.value = value;
            this.exp = exp; this.killed = killed; this.doDan = doDan;
        }
    }

    void themFloater(float value, int exp, boolean killed) {
        floaters.add(new Floater(x, y + 52f, value, exp, killed, false));
        hitT = 0.12f;
    }

    // Floater đỏ: quái đánh trúng player, vẽ số dame trên chính con quái.
    void themFloaterDo(float value) {
        floaters.add(new Floater(x, y + 52f, value, 0, false, true));
    }

    private static final Map<String, Texture> textureCache = new HashMap<>();
    // Vùng cắt frame theo anim: key "quai/<key>/<anim>".
    private static final Map<String, TextureRegion[]> regionCache = new HashMap<>();
    private static Texture pixel;

    public static Monster fromJson(JSONObject obj) {
        Monster q = new Monster();
        q.apply(obj);
        return q;
    }

    /**
     * Dot E: tao qua offline tu MapMobSpawn (map_mob_spawns). Sprite gan
     * theo TYPE cua mob_template trong mad.sql (0 dung yen, 1 di bo, 4 bay)
     * va giong theo mobTemplate (round-robin trong pool co san) — chua co
     * bang anh dung cho tung template nen KHONG doan 1-1. Qua offline chi
     * hien thi + neo mat dat; HP/dame van do server realtime khi co snapshot
     * (onSnapshot se thay the het map).
     */
    public static Monster fromOfflineSpawn(MapMobSpawn spawn) {
        Monster q = new Monster();
        q.id = "offline-" + spawn.mapId + "-" + spawn.id;
        q.baseId = spawn.mobTemplate;
        q.mapId = String.valueOf(spawn.mapId);
        q.x = spawn.x;
        q.y = spawn.y;
        q.spawnX = spawn.x;
        q.spawnY = spawn.y;
        q.hp = spawn.hp;
        q.maxHp = spawn.hp;
        q.level = spawn.level;
        q.alive = true;
        q.sprite = "quai/" + spriteTheoTemplate(spawn.mobTemplate);
        q.name = tenTheoTemplate(spawn.mobTemplate);
        // Server chi gui snapshot (onSnapshot) khi realtime co qua cho
        // map nay. Offline khong co WS update nen Monster.x/y khong bao
        // gio thay doi -> capNhatViTri() lerp ve cung 1 diem va
        // dangDiChuyen luon false -> qua dung yen. Tick client don gian:
        // dao huong quanh spawnX +/- 40px (range_move cua mob_template),
        // neu TYPE=1 (di bo) thi x dao dong, TYPE khac thi dung yen.
        q.offlineDiChuyen = spawn.mobTemplate == 1;
        return q;
    }

    /** Pool sprite theo TYPE cua mob_template (0 dung yen, 4 bay, khac di bo). */
    private static String spriteTheoTemplate(int mobTemplate) {
        String[] dungYen = {"mushroom", "goblin", "imp"};
        String[] diBo = {"mushroom", "goblin", "hydra", "beast", "werewolf", "dragon",
                "rock_golem", "troll", "imp"};
        String[] bay = {"eye", "bat", "ff_bat"};
        String[] pool;
        if (mobTemplate < 3) {
            // Template 0-2 la qua co dinh cua mad.sql (Moc nhan, Khung long,
            // Lon loi) — dung sprite dung yen/di bo theo chu ki.
            pool = (mobTemplate == 0) ? dungYen : diBo;
        } else if (mobTemplate % 3 == 0) {
            pool = bay;
        } else {
            pool = diBo;
        }
        return pool[Math.floorMod(mobTemplate, pool.length)];
    }

    /** Ten hien thi theo mob_template (bang mob_template cua mad.sql). */
    private static String tenTheoTemplate(int mobTemplate) {
        switch (mobTemplate) {
            case 0: return "Mộc nhân";
            case 1: return "Khủng long";
            case 2: return "Lợn lòi";
            case 3: return "Quỷ đất";
            case 4: return "Khủng long mẹ";
            case 5: return "Lợn lòi mẹ";
            case 6: return "Quỷ đất mẹ";
            case 7: return "Thần rằn bay";
            case 8: return "Phi long";
            case 9: return "Quỷ bay";
            case 10: return "Thần rằn mẹ";
            case 11: return "Phi long mẹ";
            case 12: return "Quỷ bay mẹ";
            default: return "Quái Lv." + mobTemplate;
        }
    }

    public void apply(JSONObject obj) {
        // Reset lerp khi quái vừa hồi sinh: tránh bay từ vị trí cũ sang spawn.
        if (!this.alive && obj.optBoolean("alive", false)) {
            renderX = Float.NaN;
            renderY = Float.NaN;
            lastX = Float.NaN;
            firstUpdate = true;
        }
        this.id = obj.optString("id", this.id);
        this.baseId = obj.optInt("baseId", this.baseId);
        this.name = obj.optString("name", this.name);
        this.mapId = obj.optString("mapId", this.mapId);
        this.x = (float) obj.optDouble("x", this.x);
        this.y = (float) obj.optDouble("y", this.y);
        this.spawnX = (float) obj.optDouble("spawnX", this.spawnX);
        this.spawnY = (float) obj.optDouble("spawnY", this.spawnY);
        this.hp = (float) obj.optDouble("hp", this.hp);
        this.maxHp = (float) obj.optDouble("maxHp", this.maxHp);
        this.level = obj.optInt("level", this.level);
        this.exp = obj.optInt("exp", this.exp);
        this.isBoss = obj.optBoolean("isBoss", this.isBoss);
        this.alive = obj.optBoolean("alive", this.alive);
        this.sprite = obj.optString("sprite", this.sprite);
        this.respawnLeft = obj.optInt("respawnLeft", 0);
        this.serverTime = obj.optLong("serverTime", this.serverTime);
    }

    private Texture texture() {
        if (sprite == null || sprite.isEmpty()) return null;
        Texture t = textureCache.get(sprite);
        if (t == null) {
            try {
                t = new Texture(sprite);
                // NearestFilter mặc định của libGDX khiến sprite 0.5x trông răng cưa.
                t.setFilter(TextureFilter.Linear, TextureFilter.Linear);
            } catch (Exception ignored) {
                return null;
            }
            textureCache.put(sprite, t);
        }
        return t;
    }

    /** Key sheet kiểu "quai/<key>/<anim>" (server gửi sprite như vậy). */
    private String sheetKey(String anim) {
        return "quai/" + spriteKey() + "/" + anim;
    }

    /** Trả key quái từ field sprite ("quai/<key>"), null nếu không phải sheet. */
    private String spriteKey() {
        if (sprite == null || !sprite.startsWith("quai/")) return null;
        int slash = sprite.indexOf('/', 5);
        return slash > 0 ? sprite.substring(5, slash) : sprite.substring(5);
    }

    private static int frameCount(MonsterSpriteDef def, String anim) {
        switch (anim) {
            case "idle": return def.idleFrames;
            case "run": return def.runFrames;
            case "attack": return def.attackFrames;
            case "hit": return def.hitFrames;
            case "death": return def.deathFrames;
            default: return def.idleFrames;
        }
    }

    private static float frameRate(MonsterSpriteDef def, String anim) {
        switch (anim) {
            case "idle": return def.idleRate;
            case "run": return def.runRate;
            case "attack": return def.attackRate;
            case "hit": return def.hitRate;
            case "death": return def.deathRate;
            default: return def.idleRate;
        }
    }

    /**
     * Cắt TextureRegion cho 1 anim từ sheet (cache theo key anim).
     * Sheet thiếu file thì trả null để ve() fallback về texture cũ.
     */
    private TextureRegion[] regions(String anim) {
        String cacheKey = sheetKey(anim);
        TextureRegion[] cached = regionCache.get(cacheKey);
        if (cached != null) return cached;
        String key = spriteKey();
        if (key == null) return null;
        MonsterSpriteDef def = MonsterSpriteDef.of(key);
        if (def == null) return null;
        Texture tex = null;
        try {
            tex = new Texture(cacheKey + ".png");
            tex.setFilter(TextureFilter.Linear, TextureFilter.Linear);
        } catch (Exception ignored) {
            return null;
        }
        int n = frameCount(def, anim);
        TextureRegion[] regions = new TextureRegion[n];
        for (int i = 0; i < n; i++) {
            regions[i] = new TextureRegion(tex, i * def.fw, 0, def.fw, def.fh);
        }
        regionCache.put(cacheKey, regions);
        return regions;
    }

    private static Texture pixel() {
        if (pixel == null) {
            Pixmap pm = new Pixmap(1, 1, Pixmap.Format.RGBA8888);
            pm.setColor(1f, 1f, 1f, 1f);
            pm.fill();
            pixel = new Texture(pm);
            pm.dispose();
        }
        return pixel;
    }

    // Lerp vị trí về tọa độ server mỗi frame (hệ số 14/s: đủ nhanh để
    // bám theo update 10Hz nhưng không nhảy hình từng frame).
    void capNhatViTri() {
        // Offline (khong co WS update): dao huong quanh spawnX +/- 40px,
        // toc do 18px/s. Server snapshot se bat duoc qua nay va tu
        // offlineDiChuyen=false vi fromJson khong set flag.
        if (offlineDiChuyen && alive) {
            offlineGoc += 18f * Gdx.graphics.getDeltaTime() * offlineHuong;
            if (offlineGoc > 40f) { offlineGoc = 40f; offlineHuong = -1f; }
            if (offlineGoc < -40f) { offlineGoc = -40f; offlineHuong = 1f; }
            x = spawnX + offlineGoc;
        }
        float prevX = renderX;
        if (firstUpdate || Float.isNaN(renderX)) {
            renderX = x;
            renderY = y;
            firstUpdate = false;
        } else {
            renderX += (x - renderX) * Math.min(1f, 14f * Gdx.graphics.getDeltaTime());
            renderY += (y - renderY) * Math.min(1f, 14f * Gdx.graphics.getDeltaTime());
        }
        // Ngưỡng di chuyển như MobSprite.gd: >3px mới coi là chạy.
        dangDiChuyen = !Float.isNaN(prevX) && Math.abs(renderX - prevX) > 0.4f;
        if (!Float.isNaN(lastX)) {
            if (renderX < lastX) flipX = true;
            else if (renderX > lastX) flipX = false;
        }
        lastX = renderX;
    }

    public void ve(SpriteBatch batch, BitmapFont font, float thoiGian) {
        ve(batch, font, thoiGian, null);
    }

    public void ve(SpriteBatch batch, BitmapFont font, float thoiGian, MapTileChung groundProfile) {
        // Đếm ngược flash/giật trên render thread, trước khi vẽ sprite.
        if (hitT > 0f) {
            hitT -= Gdx.graphics.getDeltaTime();
            if (hitT < 0f) hitT = 0f;
        }
        capNhatViTri();
        if (groundProfile != null) {
            int column = (int) (renderX / MapTileChung.KICH_THUOC_O);
            float surfaceY = groundProfile.yMatDatTaiCot(column);
            if (surfaceY >= 0f) {
                String key = spriteKey();
                MonsterSpriteDef groundSprite = key == null ? null : MonsterSpriteDef.of(key);
                renderY = surfaceY + (groundSprite != null && groundSprite.fly ? 36f : 0f);
            }
        }

        // Chết: hiện anim death 1 lần rồi mờ dần, rồi mới đếm ngược hồi sinh.
        if (!alive) {
            String key = spriteKey();
            if (key != null) {
                MonsterSpriteDef def = MonsterSpriteDef.of(key);
                TextureRegion[] regs = def == null ? null : regions("death");
                if (regs != null && regs.length > 0) {
                    thoiGianAnim += Gdx.graphics.getDeltaTime();
                    int frame = Math.min(regs.length - 1,
                        (int) (thoiGianAnim * frameRate(def, "death")));
                    float scale = isBoss ? 1.25f : 1.0f;
                    float w = def.viewW() * scale, h = def.viewH() * scale;
                    float neoY = def.neoY() * scale;
                    boolean lat = def.faceLeft ? !flipX : flipX;
                    batch.draw(regs[frame], renderX - def.cx * scale,
                        renderY + neoY - h, lat ? -w : w, h);
                }
            }
            if (respawnLeft > 0 && font != null) {
                font.setColor(1f, 0.6f, 0.3f, 1f);
                font.draw(batch, "Hồi sinh: " + respawnLeft + "s", spawnX - 30, spawnY + 42);
                font.setColor(1f, 1f, 1f, 1f);
            }
            return;
        }

        // Quái bay (eye/bat/ff_bat): neo ở tâm cy, lơ lửng trên đất.
        float w = 48f, h = 48f;
        String key = spriteKey();
        MonsterSpriteDef def = key == null ? null : MonsterSpriteDef.of(key);
        if (def != null) {
            TextureRegion[] regs = null;
            String anim = dangDiChuyen ? "run" : "idle";
            if (hitT > 0f) anim = "hit";
            // Chỉ chuyển anim khi khác hẳn; hit phải hiện ngay dù đang run.
            if (!anim.equals(animHienTai)) {
                animHienTai = anim;
                thoiGianAnim = 0f;
            }
            regs = regions(animHienTai);
            if (regs == null || regs.length == 0) {
                animHienTai = "idle";
                thoiGianAnim = 0f;
                regs = regions("idle");
            }
            if (regs != null && regs.length > 0) {
                thoiGianAnim += Gdx.graphics.getDeltaTime();
                int frame = (int) (thoiGianAnim * frameRate(def, animHienTai)) % regs.length;
                float scale = isBoss ? 1.25f : 1.0f;
                w = def.viewW() * scale;
                h = def.viewH() * scale;
                // Neo ở chân (fy) nếu đi bộ, ở tâm (cy) nếu bay.
                float neoY = def.neoY() * scale;
                float drawY = renderY + neoY - h;
                float drawX = renderX - def.cx * scale;
                if (hitT > 0f) {
                    drawX += flipX ? 4f : -4f;
                }
                boolean lat = def.faceLeft ? !flipX : flipX;
                if (hitT > 0f) {
                    batch.setColor(1.6f, 0.5f, 0.5f, 1f);
                }
                batch.draw(regs[frame], drawX, drawY, lat ? -w : w, h);
                batch.setColor(1f, 1f, 1f, 1f);
                // Thanh HP/tên neo ở đỉnh sprite (không phụ thuộc renderY).
                float barY = drawY + h + 10;
                drawHpTen(batch, font, renderX, barY, Math.max(w, 36f));
                drawFloaters(batch, font);
                return;
            }
        }

        // Fallback texture tĩnh (sprite không phải sheet quai/).
        Texture tex = texture();
        if (tex != null) {
            float scale = isBoss ? 1.6f : 1.0f;
            w = tex.getWidth() * 0.5f * scale;
            h = tex.getHeight() * 0.5f * scale;
            float drawX = renderX;
            if (hitT > 0f) {
                drawX += flipX ? 4f : -4f;
            }
            float drawW = flipX ? -w : w;
            if (hitT > 0f) {
                batch.setColor(1.6f, 0.5f, 0.5f, 1f);
            }
            batch.draw(tex, drawX, renderY, drawW, h);
            batch.setColor(1f, 1f, 1f, 1f);
        }

        // Thanh HP + tên, vẽ đè lên sprite.
        float barW = Math.max(w, 36f);
        float barY = renderY + h + 10;
        drawHpTen(batch, font, renderX, barY, barW);
        drawFloaters(batch, font);
    }

    /** Thanh HP + tên, chung cho cả nhánh sheet và fallback texture tĩnh. */
    private void drawHpTen(SpriteBatch batch, BitmapFont font, float cx, float barY, float barW) {
        batch.setColor(0f, 0f, 0f, 0.7f);
        batch.draw(pixel(), cx - 1, barY - 1, barW + 2, 6);
        batch.setColor(0.8f, 0.1f, 0.1f, 1f);
        batch.draw(pixel(), cx, barY, barW, 4);
        float ratio = maxHp > 0 ? Math.max(0f, Math.min(1f, hp / maxHp)) : 0f;
        batch.setColor(0.15f, 0.85f, 0.2f, 1f);
        batch.draw(pixel(), cx, barY, barW * ratio, 4);
        batch.setColor(1f, 1f, 1f, 1f);

        if (font != null) {
            if (isBoss) {
                font.setColor(1f, 0.85f, 0.2f, 1f);
            } else {
                font.setColor(1f, 1f, 1f, 1f);
            }
            String label = (isBoss ? "[BOSS] " : "") + name + " Lv." + level;
            font.draw(batch, label, cx + barW / 2f - 30f, barY + 14);
            font.setColor(1f, 1f, 1f, 1f);
        }
    }

    /** Số dame bay lên 900ms. Chết thì kèm "+exp Sức mạnh". */
    private void drawFloaters(SpriteBatch batch, BitmapFont font) {
        if (font != null && !floaters.isEmpty()) {
            long now = System.currentTimeMillis();
            for (Floater f : floaters) {
                float age = (now - f.born) / 900f;
                if (age > 1f) {
                    floaters.remove(f);
                    continue;
                }
                float yUp = f.y + age * 26f;
                if (f.doDan) {
                    font.setColor(1f, 0.3f, 0.25f, 1f - age);
                } else {
                    font.setColor(1f, 0.95f, 0.4f, 1f - age);
                }
                font.draw(batch, String.valueOf(Math.round(f.value)), f.x - 8, yUp);
                if (f.killed) {
                    font.setColor(0.4f, 1f, 0.5f, 1f - age);
                    font.draw(batch, "+" + f.exp + " Sức mạnh", f.x - 32, yUp + 14);
                }
            }
            font.setColor(1f, 1f, 1f, 1f);
        }
    }
}
