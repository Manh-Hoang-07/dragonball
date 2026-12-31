package dragonball.api.shared;
import dragonball.api.shared.ProtoJson;

import com.google.gson.JsonElement;
import com.google.gson.JsonObject;

public final class ProtoJson {
    private ProtoJson() {}

    public static long parseLong(JsonObject obj, String fieldName) {
        if (obj == null || fieldName == null || !obj.has(fieldName)) return 0L;
        JsonElement element = obj.get(fieldName);
        return parseLong(element);
    }

    public static long parseLong(JsonElement element) {
        if (element == null || element.isJsonNull()) return 0L;
        if (element.isJsonPrimitive()) {
            try {
                return element.getAsLong();
            } catch (Exception e) {
                return 0L;
            }
        }
        if (!element.isJsonObject()) return 0L;

        JsonObject obj = element.getAsJsonObject();
        try {
            if (obj.has("low") && obj.has("high")) {
                long low = obj.get("low").getAsLong() & 0xffffffffL;
                long high = obj.get("high").getAsLong();
                return low | (high << 32);
            }
        } catch (Exception ignored) {}
        return 0L;
    }
}
