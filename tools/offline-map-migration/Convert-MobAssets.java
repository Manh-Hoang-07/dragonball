import java.awt.Graphics2D;
import java.awt.image.BufferedImage;
import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import javax.imageio.ImageIO;

final class ConvertMobAssets {
    private static final int MOB_COUNT = 82;
    private static final int FRAME_RATE = 3;
    private static final int MAX_SHEET_DIMENSION = 4096;
    private static final int[] ALIAS_SOURCE = buildAliases();

    private static final class Frame {
        final BufferedImage image;
        final int offsetX;
        final int offsetY;

        Frame(BufferedImage image, int offsetX, int offsetY) {
            this.image = image;
            this.offsetX = offsetX;
            this.offsetY = offsetY;
        }
    }

    private static final class Mob {
        final List<Frame> frames;
        final int left;
        final int bottom;
        final int width;
        final int height;
        final List<String> warnings;

        Mob(List<Frame> frames, List<String> warnings) {
            this.frames = frames;
            this.warnings = warnings;
            int minX = Integer.MAX_VALUE;
            int maxX = Integer.MIN_VALUE;
            int minY = Integer.MAX_VALUE;
            int maxY = Integer.MIN_VALUE;
            for (Frame frame : frames) {
                minX = Math.min(minX, frame.offsetX);
                maxX = Math.max(maxX, frame.offsetX + frame.image.getWidth());
                minY = Math.min(minY, frame.offsetY);
                maxY = Math.max(maxY, frame.offsetY + frame.image.getHeight());
            }
            left = minX;
            bottom = minY;
            width = maxX - minX;
            height = maxY - minY;
        }
    }

    private ConvertMobAssets() {}

    public static void main(String[] args) throws Exception {
        if (args.length != 2) {
            throw new IllegalArgumentException("Usage: ConvertMobAssets <mob-x1-dir> <output-dir>");
        }
        Path sourceDir = Paths.get(args[0]);
        Path outputDir = Paths.get(args[1]);
        if (!Files.isDirectory(sourceDir)) {
            throw new IOException("Missing source mob directory: " + sourceDir);
        }

        Files.createDirectories(outputDir);
        List<String> report = new ArrayList<>();
        List<String> failures = new ArrayList<>();
        int converted = 0;
        for (int id = 0; id < MOB_COUNT; id++) {
            int sourceId = ALIAS_SOURCE[id] >= 0 ? ALIAS_SOURCE[id] : id;
            Path source = sourceDir.resolve(Integer.toString(sourceId));
            try {
                if (!Files.isRegularFile(source)) {
                    throw new IOException("Missing source mob " + sourceId);
                }
                Mob mob = readMob(source, sourceId);
                writeMob(outputDir.resolve(Integer.toString(id)), mob);
                report.add(id + "\t" + sourceId + "\t" + mob.frames.size()
                    + "\t" + mob.width + "\t" + mob.height + "\tCONVERTED\t"
                    + String.join("; ", mob.warnings));
                converted++;
            } catch (IOException e) {
                String reason = e.getMessage() == null ? e.getClass().getSimpleName() : e.getMessage();
                reason = reason.replace('\t', ' ').replace('\r', ' ').replace('\n', ' ');
                report.add(id + "\t" + sourceId + "\t0\t0\t0\tUNSUPPORTED\t" + reason);
                failures.add("template " + id + " (source " + sourceId + "): " + reason);
            }
        }

        Path reportPath = outputDir.resolve("MOB-ASSET-REPORT.tsv");
        Files.write(reportPath, ("template_id\tsource_asset_id\tframes\tframe_width\tframe_height\tstatus\tdetails\n"
            + String.join("\n", report) + "\n").getBytes(StandardCharsets.UTF_8));
        System.out.println("Converted " + converted + "/" + MOB_COUNT + " mob templates to " + outputDir);
        System.out.println("Aliases: 28->7, 29->8, 30->9");
        System.out.println("Report: " + reportPath);
        if (!failures.isEmpty()) {
            throw new IOException("Mob conversion has " + failures.size()
                + " unsupported template(s): " + String.join(" | ", failures));
        }
    }

    private static Mob readMob(Path path, int sourceId) throws IOException {
        byte[] file = Files.readAllBytes(path);
        try (DataInputStream input = new DataInputStream(new ByteArrayInputStream(file))) {
            int kind = input.readUnsignedByte();
            int metadataLength = input.readInt();
            if (metadataLength <= 0 || metadataLength > file.length) {
                throw new IOException("Invalid metadata length " + metadataLength + " in mob " + sourceId);
            }
            byte[] metadata = new byte[metadataLength];
            input.readFully(metadata);
            int imageLength = input.readInt();
            if (imageLength <= 0 || imageLength > input.available()) {
                throw new IOException("Invalid image length " + imageLength + " in mob " + sourceId);
            }
            byte[] imageBytes = new byte[imageLength];
            input.readFully(imageBytes);
            BufferedImage atlas = ImageIO.read(new ByteArrayInputStream(imageBytes));
            if (atlas == null) {
                throw new IOException("Mob " + sourceId + " has an unreadable PNG atlas");
            }
            return readFrames(metadata, atlas, kind, sourceId);
        }
    }

    private static Mob readFrames(byte[] metadata, BufferedImage atlas, int kind, int sourceId)
        throws IOException {
        String metadataText = new String(metadata, StandardCharsets.UTF_8);
        if (metadataText.startsWith("==== SMALLIMAGES ====")) {
            throw new IOException("unsupported text metadata (SMALLIMAGES/FRAMES/SEQUENCE); "
                + "requires the source client decoder");
        }
        try (DataInputStream input = new DataInputStream(new ByteArrayInputStream(metadata))) {
            List<String> warnings = new ArrayList<>();
            int partCount = input.readUnsignedByte();
            BufferedImage[] parts = new BufferedImage[partCount];
            for (int i = 0; i < partCount; i++) {
                int frameId = input.readUnsignedByte();
                int x;
                int y;
                if (kind == 0 || kind == 1) {
                    x = input.readUnsignedByte();
                    y = input.readUnsignedByte();
                } else {
                    x = input.readShort();
                    y = input.readShort();
                }
                int width = input.readUnsignedByte();
                int height = input.readUnsignedByte();
                if (width <= 0 || height <= 0
                        || x < 0 || y < 0
                        || x + width > atlas.getWidth() || y + height > atlas.getHeight()) {
                    warnings.add("part " + frameId + " out of atlas bounds: "
                        + x + "," + y + " " + width + "x" + height);
                    continue;
                }
                if (frameId >= parts.length) {
                    warnings.add("part id " + frameId + " exceeds part count " + parts.length);
                    continue;
                }
                parts[frameId] = atlas.getSubimage(x, y, width, height);
            }

            int poseCount = input.readUnsignedShort();
            if (poseCount <= 0 || poseCount > 255) {
                throw new IOException("Invalid pose count " + poseCount + " in mob " + sourceId);
            }
            int canvasSize = kind == 0 ? 400 : 1000;
            int pivot = canvasSize / 4;
            if (kind != 0) pivot = canvasSize / 2;
            List<Frame> frames = new ArrayList<>(poseCount);
            for (int pose = 0; pose < poseCount; pose++) {
                int pieceCount = input.readUnsignedByte();
                BufferedImage canvas = new BufferedImage(
                    canvasSize, canvasSize, BufferedImage.TYPE_INT_ARGB);
                Graphics2D graphics = canvas.createGraphics();
                try {
                    for (int piece = 0; piece < pieceCount; piece++) {
                        int x = input.readShort();
                        int y = input.readShort();
                        int partId = input.readUnsignedByte();
                        if (partId >= parts.length || parts[partId] == null) {
                            warnings.add("pose " + pose + " references missing part " + partId);
                            continue;
                        }
                        int drawX = pivot + x;
                        int drawY = pivot + y;
                        BufferedImage image = parts[partId];
                        if (drawX < 0 || drawY < 0
                                || drawX + image.getWidth() > canvasSize
                                || drawY + image.getHeight() > canvasSize) {
                            throw new IOException("Pose bounds exceed canvas in mob " + sourceId);
                        }
                        graphics.drawImage(image, drawX, drawY, null);
                    }
                } finally {
                    graphics.dispose();
                }
                Frame frame = trim(canvas, pivot);
                if (frame == null) {
                    warnings.add("pose " + pose + " has no drawable parts");
                } else {
                    frames.add(frame);
                }
            }
            if (frames.isEmpty()) {
                throw new IOException("No drawable poses in mob " + sourceId);
            }

            if (kind == 0 && input.available() >= 2) {
                int durationCount = input.readUnsignedShort();
                if (durationCount * 2 > input.available()) {
                    throw new IOException("Truncated frame durations in mob " + sourceId);
                }
            }
            return new Mob(frames, warnings);
        } catch (IOException e) {
            throw new IOException("Could not decode mob " + sourceId + ": " + e.getMessage(), e);
        }
    }

    private static Frame trim(BufferedImage canvas, int pivot) {
        int left = canvas.getWidth();
        int top = canvas.getHeight();
        int right = -1;
        int bottom = -1;
        for (int y = 0; y < canvas.getHeight(); y++) {
            for (int x = 0; x < canvas.getWidth(); x++) {
                if ((canvas.getRGB(x, y) >>> 24) == 0) continue;
                left = Math.min(left, x);
                top = Math.min(top, y);
                right = Math.max(right, x);
                bottom = Math.max(bottom, y);
            }
        }
        if (right < left || bottom < top) return null;
        int width = right - left + 1;
        int height = bottom - top + 1;
        BufferedImage image = canvas.getSubimage(left, top, width, height);
        int offsetX = left - pivot;
        int offsetY = pivot - (top + height);
        return new Frame(image, offsetX, offsetY);
    }

    private static void writeMob(Path outputDir, Mob mob) throws IOException {
        Files.createDirectories(outputDir);
        int maxColumns = MAX_SHEET_DIMENSION / mob.width;
        int maxRows = MAX_SHEET_DIMENSION / mob.height;
        if (maxColumns == 0 || maxRows == 0
                || (long) maxColumns * maxRows < mob.frames.size()) {
            throw new IOException("Frames exceed " + MAX_SHEET_DIMENSION
                + "x" + MAX_SHEET_DIMENSION + " atlas limit");
        }
        int columns = Math.min(mob.frames.size(), maxColumns);
        int rows = (mob.frames.size() + columns - 1) / columns;
        if (rows > maxRows) {
            columns = (mob.frames.size() + maxRows - 1) / maxRows;
            rows = (mob.frames.size() + columns - 1) / columns;
        }
        BufferedImage sheet = new BufferedImage(
            mob.width * columns, mob.height * rows, BufferedImage.TYPE_INT_ARGB);
        Graphics2D graphics = sheet.createGraphics();
        try {
            for (int i = 0; i < mob.frames.size(); i++) {
                Frame frame = mob.frames.get(i);
                int column = i % columns;
                int row = i / columns;
                int x = column * mob.width + frame.offsetX - mob.left;
                int bottomOffset = frame.offsetY - mob.bottom;
                int y = row * mob.height + mob.height - bottomOffset - frame.image.getHeight();
                graphics.drawImage(frame.image, x, y, null);
            }
        } finally {
            graphics.dispose();
        }
        Path imagePath = outputDir.resolve("frames.png");
        if (!ImageIO.write(sheet, "png", imagePath.toFile())) {
            throw new IOException("No PNG writer for " + imagePath);
        }
        String metadata = "frameCount=" + mob.frames.size() + "\n"
            + "frameWidth=" + mob.width + "\n"
            + "frameHeight=" + mob.height + "\n"
            + "offsetX=" + mob.left + "\n"
            + "offsetY=" + mob.bottom + "\n"
            + "columns=" + columns + "\n"
            + "frameRate=" + FRAME_RATE + "\n";
        Files.write(outputDir.resolve("frames.txt"), metadata.getBytes(StandardCharsets.UTF_8));
    }

    private static int[] buildAliases() {
        int[] aliases = new int[MOB_COUNT];
        Arrays.fill(aliases, -1);
        aliases[28] = 7;
        aliases[29] = 8;
        aliases[30] = 9;
        return aliases;
    }
}
