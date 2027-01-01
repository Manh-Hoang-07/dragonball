package dragonball.game.map;
import dragonball.game.map.NpcServerData;

public class NpcServerData {
    public int id;
    public int npc_base_id;
    public String ten_npc;
    public String loai_npc;
    public int map_id;
    public float x;
    public float y;
    public boolean is_active;
    // Du lieu offline (Dot 5): npc_template.head/body/leg/avatar, map tu
    // map_npcs. -1 khi server cu khong gui (legacy npc_bases).
    public int head = -1;
    public int body = -1;
    public int leg = -1;
    public int avatar = -1;
}
