package dragonball.game.map;
import dragonball.game.map.HitboxDat;

public class HitboxDat {
    public float x, y, width, height;
    /** Bục một chiều: chỉ va chạm khi rơi xuống từ trên, nhảy xuyên từ dưới lên. */
    public boolean motChieu = false;

    public HitboxDat(float x, float y, float width, float height) {
        this.x = x;
        this.y = y;
        this.width = width;
        this.height = height;
    }

    // Va chạm từ TRÊN (để xử lý tiếp đất)
    public boolean vaChamTuTren(float nx, float ny, float nrong, float ncao, float vy) {
        return vy <= 0 &&
            nx + nrong > x &&
            nx < x + width &&
            ny >= y + height - 5 &&
            ny <= y + height;
    }

    // Va chạm từ DƯỚI (đập đầu vào nền phía trên)
    public boolean vaChamTuDuoi(float nx, float ny, float nrong, float ncao, float vy) {
        if (motChieu) return false;
        return vy > 0 &&
            nx + nrong > x &&
            nx < x + width &&
            ny + ncao >= y &&
            ny + ncao <= y + 7f;
    }

    public boolean vaChamBenPhai(float nx, float ny, float nrong, float ncao) {
        if (motChieu) return false;
        return nx <= x + width && nx + nrong > x + width - 1.5 &&
            ny + ncao > y && ny < y + height;
    }

    public boolean vaChamBenTrai(float nx, float ny, float nrong, float ncao) {
        if (motChieu) return false;
        return nx + nrong >= x && nx < x + 1.5 &&
            ny + ncao > y && ny < y + height;
    }
}
