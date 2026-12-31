package dragonball.app;
import dragonball.app.PlayerStateSnapshot;
import dragonball.game.disciple.Disciple;

import dragonball.game.disciple.DiscipleState;
import dragonball.game.player.PlayerCharacterState;

public class PlayerStateSnapshot {
    public float x;
    public float y;
    public PlayerCharacterState trangThai;

    public PlayerStateSnapshot(float x, float y) {
        this.x = x;
        this.y = y;
    }
}
