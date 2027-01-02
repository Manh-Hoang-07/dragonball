package dragonball.game.monster;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.Texture.TextureFilter;
import com.badlogic.gdx.graphics.g2d.TextureRegion;
import com.badlogic.gdx.files.FileHandle;

import java.util.HashMap;
import java.util.Map;

final class NroMobSprite {
    private static final Map<Integer, NroMobSprite> CACHE = new HashMap<>();

    final int frameCount;
    final int frameWidth;
    final int frameHeight;
    final int offsetX;
    final int offsetY;
    final int columns;
    final int frameRate;
    private final TextureRegion[] frames;

    private NroMobSprite(int id, Metadata metadata) {
        String path = "quai/nro/" + id + "/";
        FileHandle image = Gdx.files.internal(path + "frames.png");
        if (!image.exists()) {
            throw new IllegalStateException("Missing converted NRO mob image: " + image.path());
        }
        Texture texture = new Texture(image);
        texture.setFilter(TextureFilter.Linear, TextureFilter.Linear);
        int rows = (metadata.frameCount + metadata.columns - 1) / metadata.columns;
        if (texture.getWidth() != metadata.frameWidth * metadata.columns
                || texture.getHeight() != metadata.frameHeight * rows) {
            texture.dispose();
            throw new IllegalStateException("Converted NRO mob atlas dimensions do not match metadata: "
                + image.path());
        }

        frameCount = metadata.frameCount;
        frameWidth = metadata.frameWidth;
        frameHeight = metadata.frameHeight;
        offsetX = metadata.offsetX;
        offsetY = metadata.offsetY;
        columns = metadata.columns;
        frameRate = metadata.frameRate;
        frames = new TextureRegion[frameCount];
        for (int i = 0; i < frameCount; i++) {
            frames[i] = new TextureRegion(texture,
                (i % columns) * frameWidth, (i / columns) * frameHeight,
                frameWidth, frameHeight);
        }
    }

    static NroMobSprite load(int id) {
        NroMobSprite cached = CACHE.get(id);
        if (cached != null) return cached;

        String path = "quai/nro/" + id + "/frames.txt";
        FileHandle metadataFile = Gdx.files.internal(path);
        if (!metadataFile.exists()) {
            throw new IllegalStateException("Missing converted NRO mob metadata: "
                + metadataFile.path());
        }
        NroMobSprite sprite = new NroMobSprite(id, Metadata.parse(metadataFile.readString("UTF-8")));
        CACHE.put(id, sprite);
        return sprite;
    }

    TextureRegion frame(int index) {
        return frames[index];
    }

    static final class Metadata {
        final int frameCount;
        final int frameWidth;
        final int frameHeight;
        final int offsetX;
        final int offsetY;
        final int columns;
        final int frameRate;

        private Metadata(int frameCount, int frameWidth, int frameHeight,
                         int offsetX, int offsetY, int columns, int frameRate) {
            this.frameCount = frameCount;
            this.frameWidth = frameWidth;
            this.frameHeight = frameHeight;
            this.offsetX = offsetX;
            this.offsetY = offsetY;
            this.columns = columns;
            this.frameRate = frameRate;
        }

        static Metadata parse(String text) {
            Map<String, String> values = new HashMap<>();
            for (String line : text.split("\\r?\\n")) {
                if (line.isEmpty()) continue;
                int separator = line.indexOf('=');
                if (separator <= 0 || separator == line.length() - 1) {
                    throw new IllegalArgumentException("Invalid NRO mob metadata line: " + line);
                }
                String key = line.substring(0, separator);
                if (values.put(key, line.substring(separator + 1)) != null) {
                    throw new IllegalArgumentException("Duplicate NRO mob metadata key: " + key);
                }
            }
            int frameCount = requiredInt(values, "frameCount");
            int frameWidth = requiredInt(values, "frameWidth");
            int frameHeight = requiredInt(values, "frameHeight");
            int offsetX = requiredInt(values, "offsetX");
            int offsetY = requiredInt(values, "offsetY");
            int columns = requiredInt(values, "columns");
            int frameRate = requiredInt(values, "frameRate");
            if (frameCount <= 0 || frameWidth <= 0 || frameHeight <= 0
                    || columns <= 0 || columns > frameCount || frameRate <= 0) {
                throw new IllegalArgumentException("Invalid NRO mob frame metadata");
            }
            return new Metadata(frameCount, frameWidth, frameHeight,
                offsetX, offsetY, columns, frameRate);
        }

        private static int requiredInt(Map<String, String> values, String key) {
            String value = values.get(key);
            if (value == null) {
                throw new IllegalArgumentException("Missing NRO mob metadata key: " + key);
            }
            try {
                return Integer.parseInt(value);
            } catch (NumberFormatException e) {
                throw new IllegalArgumentException("Invalid NRO mob metadata value for " + key, e);
            }
        }
    }
}
