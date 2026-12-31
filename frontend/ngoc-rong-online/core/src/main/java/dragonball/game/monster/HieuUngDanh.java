package dragonball.game.monster;
import dragonball.game.monster.HieuUngDanh;
import dragonball.game.monster.Monster;
import dragonball.ui.gameplay.hud.GameplayHUD;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.Pixmap;
import com.badlogic.gdx.graphics.Texture;
import com.badlogic.gdx.graphics.Texture.TextureFilter;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.g2d.TextureRegion;

import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

/**
 * Hiệu ứng đánh phía client (chỉ hình ảnh, không tính dame).
 * Server vẫn là nguồn chính: floater số dame + flash đỏ của Monster đến từ
 * monster_combat. File này chỉ vẽ: đạn Ki bay từ player tới quái (skill 2),
 * tia nổ nhỏ khi trúng (đòn thường / skill 1), nổ lớn AoE (skill 5).
 * Dùng sprite sẵn có của game: hieuungkynang/11040.png (quả cầu Ki),
 * hieuunggame/bien_khi/bom1.png, bom2.png (tia nổ).
 * Chỉ được gọi từ render thread (GameplayHUD.dungSkill / clickAttack / các
 * Gameplay screen/HUD render), không có truy cập đa luồng.
 */
public final class HieuUngDanh {
    private static final List<DanKi> danKi = new ArrayList<>();
    private static final List<No> no = new ArrayList<>();
    private static Texture danKiTex;
    private static Texture bom1Tex;
    private static Texture bom2Tex;

    private HieuUngDanh() {
    }

    private static void load() {
        if (danKiTex != null) return;
        danKiTex = new Texture("hieuung/hieuungkynang/11040.png");
        bom1Tex = new Texture("hieuung/hieuunggame/bien_khi/bom1.png");
        bom2Tex = new Texture("hieuung/hieuunggame/bien_khi/bom2.png");
        for (Texture t : new Texture[]{danKiTex, bom1Tex, bom2Tex}) {
            t.setFilter(TextureFilter.Linear, TextureFilter.Linear);
        }
    }

    private static final class DanKi {
        final float sx, sy, tx, ty;
        float x, y, vx, vy, t, dur;

        DanKi(float x, float y, float tx, float ty) {
            this.sx = x;
            this.sy = y;
            this.tx = tx;
            this.ty = ty;
            this.x = x;
            this.y = y;
            float dx = tx - x, dy = ty - y;
            float dist = (float) Math.hypot(dx, dy);
            this.dur = Math.max(0.08f, dist / 750f);
            this.vx = dx / dur;
            this.vy = dy / dur;
        }
    }

    private static final class No {
        final float x, y, radius, dur;
        float t;

        No(float x, float y, float radius, float dur) {
            this.x = x;
            this.y = y;
            this.radius = radius;
            this.dur = dur;
        }
    }

    /** Bắn 1 quả cầu Ki từ (x, y) tới (tx, ty). Dùng cho skill 2. */
    public static void banDanKi(float x, float y, float tx, float ty) {
        load();
        danKi.add(new DanKi(x, y, tx, ty));
    }

    /** Tia nổ nhỏ tại vị trí trúng. Dùng cho đòn thường và skill 1. */
    public static void hit(float x, float y) {
        load();
        no.add(new No(x, y, 34f, 0.18f));
    }

    /** Nổ lớn AoE (tầm 260) tại vị trí player. Dùng cho skill 5. */
    public static void noLon(float x, float y) {
        load();
        no.add(new No(x, y, 260f, 0.6f));
    }

    /** Cập nhật + vẽ mọi hiệu ứng. Gọi ngay sau nhanVat.ve() trong render. */
    public static void ve(SpriteBatch batch) {
        if (danKi.isEmpty() && no.isEmpty()) return;
        load();
        float d = Gdx.graphics.getDeltaTime();

        // Cập nhật vị trí
        Iterator<DanKi> it = danKi.iterator();
        while (it.hasNext()) {
            DanKi dk = it.next();
            dk.t += d;
            if (dk.t >= dk.dur) {
                it.remove();
            } else {
                dk.x += dk.vx * d;
                dk.y += dk.vy * d;
            }
        }
        Iterator<No> itNo = no.iterator();
        while (itNo.hasNext()) {
            No n = itNo.next();
            n.t += d;
            if (n.t >= n.dur) itNo.remove();
        }

        // Vẽ nổ trước, đạn Ki đè lên trên.
        for (No n : no) {
            float p = n.t / n.dur; // 0..1
            float grow = 0.6f + 1.2f * p;
            float w = n.radius * 2f * grow;
            float h = w;
            Texture tex = p < 0.5f ? bom1Tex : bom2Tex;
            batch.setColor(1f, 1f, 1f, 1f - p * 0.85f);
            batch.draw(tex, n.x - w / 2f, n.y - h / 2f, w, h);
            // Vòng thứ hai xoay 45 độ cho nổ lớn, tạo cảm giác lan tỏa.
            if (n.radius > 100f) {
                float w2 = n.radius * 2.2f * grow;
                batch.setColor(1f, 1f, 1f, (1f - p * 0.85f) * 0.55f);
                batch.draw(new TextureRegion(tex), n.x - w2 / 2f, n.y - w2 / 2f,
                    w2 / 2f, w2 / 2f, w2, w2, 1f, 1f, 45f);
            }
            batch.setColor(1f, 1f, 1f, 1f);
        }

        for (DanKi dk : danKi) {
            float angle = (float) Math.toDegrees(Math.atan2(dk.vy, dk.vx));
            float w = 26f, h = 26f;
            // Vầng sáng sau quả cầu.
            batch.setColor(0.5f, 0.8f, 1f, 0.35f);
            batch.draw(danKiTex, dk.x - w * 0.8f, dk.y - h * 0.8f, w * 1.6f, h * 1.6f);
            batch.setColor(1f, 1f, 1f, 1f);
            batch.draw(new TextureRegion(danKiTex), dk.x - w / 2f, dk.y - h / 2f,
                w / 2f, h / 2f, w, h, 1f, 1f, angle);
        }
    }
}
