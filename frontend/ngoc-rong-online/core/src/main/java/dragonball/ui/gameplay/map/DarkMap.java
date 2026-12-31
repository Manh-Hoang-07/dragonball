package dragonball.ui.gameplay.map;
import dragonball.ui.gameplay.map.DarkMap;
import dragonball.ui.gameplay.map.CameraManager;
import dragonball.ui.gameplay.popup.DragonWishHUD;

import com.badlogic.gdx.Gdx;
import com.badlogic.gdx.graphics.GL20;
import com.badlogic.gdx.graphics.g2d.SpriteBatch;
import com.badlogic.gdx.graphics.glutils.ShapeRenderer;
import dragonball.session.SessionManager;
import dragonball.realtime.state.RongThanState;

public class DarkMap {
    public static void veDarkMap(ShapeRenderer shapeRenderer, CameraManager camManager, String MAP_NAME) {
        RongThanState rongThanState = SessionManager.getRongThanState();
        // Điều kiện cũ: Phải đúng map mới thành map tối
        boolean duDieuKienDarkMapCu = rongThanState != null && rongThanState.map.equals(MAP_NAME);
        // Điều kiện mới: chỉ cần có map đang tối thì các map khác cũng tối theo (behavior như phim)
        boolean duDieuKienDarkMapMoi = rongThanState != null;
        if (!duDieuKienDarkMapMoi) return;

        shapeRenderer.setProjectionMatrix(camManager.uiCamera.combined);
        Gdx.gl.glEnable(GL20.GL_BLEND);
        shapeRenderer.setColor(0f, 0f, 0f,
            rongThanState.ngocRongUoc.equals("Ngọc Rồng Sao Đen") ? 0.6f : 0.5f);
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled);
        shapeRenderer.rect(0, 0, 1020, 610);
        shapeRenderer.end();
        shapeRenderer.setProjectionMatrix(camManager.camera.combined);
    }

    public static void veRongThan(SpriteBatch batch, String MAP_NAME) {
        RongThanState rongThanState = SessionManager.getRongThanState();
        // Vẽ rồng thần khác behavior của map tối
        // Map tối có thể all map nhưng rồng thân chỉ được xuất hiện ở map của người ước
        if (rongThanState != null && rongThanState.map.equals(MAP_NAME)) {
            DragonWishHUD.veRongThan(batch, rongThanState.ngocRongUoc, rongThanState.nguoiUocId,(float) rongThanState.x,(float) rongThanState.y);
        }
    }
}
