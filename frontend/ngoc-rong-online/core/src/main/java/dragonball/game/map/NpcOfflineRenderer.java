package dragonball.game.map;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.files.FileHandle;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

import java.util.HashMap;
import java.util.Map;

/**
 * Render NPC offline theo npc_template.head/body/leg (id cua bang `part`).
 * Moi part la danh sach PartDetail(iconId, dx, dy); ve icon/x1/<iconId>.png
 * tai (baseX + dx, baseY + dy). Du lieu part tu assets/data/npc_parts.json
 * (trich tu mad.sql bang Convert-NpcParts.ps1). Thu tu ve: leg, body, head,
 * roi avatar (avatar la id cua mot part dac biet, ve tren cung).
 *
 * Cach ve cua NRO goc: PartDetail ve tai toa do nguyen do, iconId == 0 bo qua.
 * Neu part khong co trong JSON (hoac icon thieu) -> bo qua part do, khong crash.
 */
public final class NpcOfflineRenderer {
    private NpcOfflineRenderer() {}

    private static final class PartDetail {
        final int iconId;
        final int dx;
        final int dy;
        PartDetail(int iconId, int dx, int dy) {
            this.iconId = iconId;
            this.dx = dx;
            this.dy = dy;
        }
    }

    private static final class PartData {
        final int type;
        final PartDetail[] details;
        PartData(int type, PartDetail[] details) {
            this.type = type;
            this.details = details;
        }
    }

    private static Map<Integer, PartData> parts;
    private static final Map<Integer, Texture> iconCache = new HashMap<>();

    private static synchronized Map<Integer, PartData> napParts() {
        if (parts != null) return parts;
        parts = new HashMap<>();
        try {
            FileHandle f = Gdx.files.internal("data/npc_parts.json");
            if (!f.exists()) return parts;
            JsonArray array = JsonParser.parseString(f.readString()).getAsJsonArray();
            for (JsonElement el : array) {
                JsonObject obj = el.getAsJsonObject();
                int id = obj.get("id").getAsInt();
                int type = obj.has("type") ? obj.get("type").getAsInt() : -1;
                JsonArray detArr = obj.has("details") && obj.get("details").isJsonArray()
                        ? obj.getAsJsonArray("details") : new JsonArray();
                PartDetail[] details = new PartDetail[detArr.size()];
                for (int i = 0; i < detArr.size(); i++) {
                    JsonObject d = detArr.get(i).getAsJsonObject();
                    details[i] = new PartDetail(
                            d.get("iconId").getAsInt(),
                            d.get("dx").getAsInt(),
                            d.get("dy").getAsInt());
                }
                parts.put(id, new PartData(type, details));
            }
        } catch (Exception e) {
            Gdx.app.error("NpcOfflineRenderer", "Khong nap duoc npc_parts.json: " + e.getMessage());
        }
        return parts;
    }

    public static boolean coPart(int partId) {
        return partId > 0 && napParts().containsKey(partId);
    }

    /** Ve NPC tai (x, y) theo base y (chan dat). Tra true neu co part nao ve duoc. */
    public static boolean ve(SpriteBatch batch, float x, float y,
                             int head, int body, int leg, int avatar) {
        boolean coGiVe = false;
        if (leg > 0) coGiVe |= vePart(batch, x, y, leg);
        if (body > 0) coGiVe |= vePart(batch, x, y, body);
        if (head > 0) coGiVe |= vePart(batch, x, y, head);
        if (avatar > 0) coGiVe |= vePart(batch, x, y, avatar);
        return coGiVe;
    }

    private static boolean vePart(SpriteBatch batch, float x, float y, int partId) {
        PartData part = napParts().get(partId);
        if (part == null) return false;
        boolean co = false;
        for (PartDetail d : part.details) {
            if (d.iconId == 0) continue;
            Texture tex = icon(d.iconId);
            if (tex == null) continue;
            batch.draw(tex, x + d.dx, y + d.dy);
            co = true;
        }
        return co;
    }

    private static Texture icon(int iconId) {
        Texture tex = iconCache.get(iconId);
        if (tex != null) return tex;
        FileHandle f = Gdx.files.internal("icon/x1/" + iconId + ".png");
        if (!f.exists()) return null;
        try {
            tex = new Texture(f);
            iconCache.put(iconId, tex);
        } catch (Exception e) {
            tex = null;
        }
        return tex;
    }

    public static void dispose() {
        for (Texture tex : iconCache.values()) tex.dispose();
        iconCache.clear();
    }
}
