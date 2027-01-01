package dragonball.game.monster;

/**
 * 1 row cua map_mob_spawns (Dot E): spawn offline tu cot mobs cua
 * map_template ([mobTemplate, level, hp, x, y]). mob_template la id cua
 * bang mob_template trong mad.sql (TYPE: 0 dung yen, 1 di bo, 4 bay).
 */
public final class MapMobSpawn {
    public final int id;
    public final int mapId;
    public final int mobTemplate;
    public final int level;
    public final int hp;
    public final int x;
    public final int y;
    /** mob_template.TYPE: 0 dung yen, 1 di bo, 4 bay (JOIN mob_templates). */
    public final int type;
    /** mob_template.range_move: ban kinh dao huong quanh spawn. */
    public final int rangeMove;
    /** mob_template.speed: toc do dao huong (1/2/3). */
    public final int speed;

    public MapMobSpawn(int id, int mapId, int mobTemplate, int level, int hp, int x, int y) {
        this(id, mapId, mobTemplate, level, hp, x, y, 1, 33, 1);
    }

    public MapMobSpawn(int id, int mapId, int mobTemplate, int level, int hp, int x, int y,
                       int type, int rangeMove, int speed) {
        this.id = id;
        this.mapId = mapId;
        this.mobTemplate = mobTemplate;
        this.level = level;
        this.hp = hp;
        this.x = x;
        this.y = y;
        this.type = type;
        this.rangeMove = rangeMove;
        this.speed = speed;
    }
}
