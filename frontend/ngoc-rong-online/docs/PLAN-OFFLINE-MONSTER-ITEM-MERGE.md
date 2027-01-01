# Kế hoạch 2: thay quái/boss và gộp item từ Nro-Offline

Ngày: 2027-01-01

> Mục tiêu: thay toàn bộ 18 quái hiện tại bằng danh mục mob/boss offline,
> đồng thời gộp 504 item offline vào hệ thống item hiện tại thay vì ghi đè.
>
> Phạm vi: không thực hiện trong kế hoạch này. Tài liệu mô tả import, migration,
> mapping, rewrite runtime và nghiệm thu.

---

## 1. Tình trạng đã xác nhận

### Nguồn có thể dùng trực tiếp

| Loại nguồn | Đường dẫn/thành phần | Mục đích |
|---|---|---|
| Database offline | `D:\Projects\Sources\Nro-Offline_src\sql.zip\mad.sql` | Mob, item, NPC, shop và type |
| Jar server offline | `D:\Projects\Sources\Nro-Offline_src\src\dist\mad.jar` | Class MobTemplate, ItemTemplate, Map, NPC tham khảo |
| Resource quái offline | `D:\Projects\Sources\Nro-Offline_src\src\data\girlkun\res\x1 in jar\img\`, `mainImage\`, `t\` | Tài nguyên animation/sprite nếu ánh xạ được |
| Resource item offline | `D:\Projects\Sources\Nro-Offline_src\src\data\girlkun\res\x1 in jar\img\`, `SmallImage\`, `mainImage\` | Icon item và sprite trang bị |
| Map spawn offline | `mad.sql\mob_template`, `map_template` và data spawn | Spawn và tên quái theo map |
| Catalog quái hiện tại | `backend\dragonboy-game-service-go\internal\game\monster\data.go` | Danh sách runtime cũ cần thay |
| Seed quái hiện tại | `backend\seeds\dev_monster_seed.sql` | Seed DB cũ cần thay |
| Catalog sprite hiện tại | [MonsterSpriteDef.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/monster/MonsterSpriteDef.java) | Metadata sheet hiện tại; dùng làm reference mapping |
| Item runtime hiện tại | [ItemUtility.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/item/ItemUtility.java), [ItemData.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/item/ItemData.java) | Catalog/static item hiện tại cần merge |
| Item API hiện tại | [ItemApi.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/api/item/ItemApi.java) | API inventory/catalog giữ backward compatibility |

Folder `Nro-Offline_src` không chứa source `.java` riêng. Khi tham khảo code
offline, dùng `javap -classpath mad.jar com.girlkun.models.mob.Mob`,
`javap -classpath mad.jar com.girlkun.models.mob.MobTemplate`,
`javap -classpath mad.jar com.girlkun.models.item.Item`,
`javap -classpath mad.jar com.girlkun.models.Template$ItemTemplate` và các class
liên quan; sau đó viết lại theo Java/Go/PostgreSQL của source hiện.

### 1.1 Nguyên tắc thống nhất

Sau migration không được có hai hệ thống quái/item hoạt động độc lập:

- Không giữ seed 18 quái offline/online chạy song song.
- Không để frontend tự phân nhánh quái offline và quái hiện tại.
- Không để item offline dùng parser riêng, item hiện tại dùng parser khác.
- Tất cả quái đi qua một `MonsterCatalog -> MonsterSpawn -> MonsterRuntime`.
- Tất cả item đi qua một `ItemCatalog -> ItemInstance -> Inventory -> API`.
- ID hiển thị hoặc ID database trùng nhau phải dùng `source + source_id` trong
  bảng mapping thay vì ghi đè.

### Quái hiện tại

Source hiện có **18 base quái/boss**:

- 15 quái thường/bay:
  Nấm độc, Goblin rừng, Sói sói, Sói băng, Quỷ lửa, Gnoll hoang,
  Xương khô, Hydra lửa, Troll đá, Thú gai, Sâu lửa, Slime xanh,
  Mắt đỏ, Dơi đêm, Dơi ma.
- 3 boss:
  Golem đá, Lão thần chết, Rồng đen.

Runtime hiện đọc seed Go tĩnh và DB seed PostgreSQL.

### Quái offline

SQL `mob_template` có **82 template quái**, gồm:

Mộc nhân, Khủng long, Lợn lòi, Quỷ đất, Khủng long mẹ, Lợn lòi mẹ,
Quỷ đất mẹ, Thằn lằn bay, Phi long, Quỷ bay, Thằn lằn mẹ, Phi long mẹ,
Quỷ bay mẹ, Ốc mượn hồn, Ốc sên, Heo Xayda mẹ, Heo rừng, Heo da xanh,
Heo Xayda, Heo rừng mẹ, Heo xanh mẹ, Alien, Bulon, Ukulele, Quỷ mập,
Tambourine, Drum, Akkuman, Thằn lằn bay 2, Phi long 2, Quỷ bay 2,
Không tặc, Quỷ đầu to, Quỷ địa ngục, Lính độc nhãn, Sói xám, Robot bay,
Robot thép, Nappa, Soldier, Appule, Raspberry, Thằn lằn xanh,
Quỷ đầu nhọn, Quỷ đầu vàng, Quỷ da tím, Quỷ già, Cá sấu, Dơi da xanh,
Quỷ chim, Lính đầu trọc, Lính tai dài, Lính vũ trụ, Khỉ lông đen,
Khỉ giáp sắt, Khỉ lông đỏ, Khỉ lông vàng, Xên con cấp 1–8, Tai tím,
Abo, Kado, Da xanh, Hirudegarn, Vua Bạch Tuộc, Rôbốt bảo vệ, Kawazu,
Kinkarn, Arbee, Cỗ máy hủy diệt, Gấu tướng cướp, Khỉ lông xanh,
Taburine Đỏ, Cabira, Tobi.

`mob_template` hiện không có cột `is_boss`. Đợt import phải:

1. Đọc spawn/map và tên để xác định boss;
2. Đánh dấu riêng boss trong bảng mapping;
3. Không suy đoán boss chỉ theo từ “quỷ”, “thằn lằn” hoặc “mẹ”.

Danh sách boss tạm cần xác nhận qua map/spawn source offline, tối thiểu bao gồm
Nhóm boss có tên riêng hoặc mob đặc biệt. Không copy tên boss bằng ánh xạ thủ công
chưa có tài liệu.

### Item offline

SQL `item_template` có **504 item**:

- Áo 36
- Quần 36
- Găng 36
- Giày 36
- Rada 12
- Cải trang/avatar 77
- Các sách kỹ năng
- Đậu thần
- Ngọc Rồng
- Đồ ăn
- Vàng/Ngọc
- Bùa
- Đá nâng cấp
- Mảnh đá vụn
- Vật phẩm nhiệm vụ
- Ngọc rồng/Ngọc đen
- Nón, set, cải trang, item event

Source hiện đang đọc item qua API/database và một số catalog tĩnh.

---

## 2. Quy tắc thay quái

### 2.1.1 Nguồn code quái cần thay

**Source hiện:**

- [data.go](/D:/Projects/Sources/dragonball/backend/dragonboy-game-service-go/internal/game/monster/data.go):
  static `Bases`/`Spawns`.
- [dev_monster_seed.sql](/D:/Projects/Sources/dragonball/backend/seeds/dev_monster_seed.sql):
  seed PostgreSQL 18 base.
- [Monster.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/monster/Monster.java):
  model snapshot/quái client.
- [MonsterSpriteDef.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/monster/MonsterSpriteDef.java):
  metadata sprite cắt frame.
- [MonsterManager.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/monster/MonsterManager.java):
  state/spawn client.

**Source offline tham khảo:**

- SQL: `mob_template.id`, `name`, `hp`, `range_move`, `speed`, `dart_type`,
  `percent_dame`, `percent_tiem_nang`.
- SQL: spawn/special mob trong `map_template.mobs`.
- Jar: `com.girlkun.models.mob.Mob`, `MobTemplate`, `Map.initMob`,
  `MobManager` nếu có trong `mad.jar`.

Người triển khai chạy:

```powershell
cd D:\Projects\Sources\Nro-Offline_src
jar tf src\dist\mad.jar | Select-String 'mob|Mob|item|Item'
javap -classpath src\dist\mad.jar -p com.girlkun.models.Template`$MobTemplate
javap -classpath src\dist\mad.jar -p com.girlkun.models.map.Map
```

### 2.1 Thay, không gộp

- Xóa seed quái 18 base khỏi runtime chính.
- Không giữ fallback “Nấm độc/Goblin/Rồng đen” trong Go data mặc định.
- Import 82 template offline làm catalog chính.
- Dùng ID offline `mob_template.id` làm `monster_base_id`.
- Spawn offline được ánh xạ sang map mới.

### 2.2 Mapping boss

Tạo bảng import tách biệt:

```sql
monster_bosses (
  monster_base_id,
  boss_kind,
  health_scale,
  respawn_s,
  reward_profile
)
```

Không đặt boss bằng ID cứng trong frontend. Backend đọc catalog và cờ
`is_boss`.

Boss ID phải được xác nhận từ:

- spawn event;
- special boss map;
- sprite/animation;
- source offline Java;
- map/mob presence.

Nếu offline không khai báo rõ boss, đợt import dừng và ghi danh sách cần review
thay vì mặc định tất cả mob là boss.

---

## 3. Chuẩn bị database

### Đợt 0 - Export source offline

Từ `mad.sql` export:

- `mob_template`;
- `map_template`;
- mob spawn liên quan map;
- `item_template`;
- `item_option_template`;
- `item_shop`;
- `item_shop_option`;
- `skill_template`;
- `type_item`.

Sinh file staging:

```text
monster_catalog.csv
monster_boss_review.csv
monster_spawn.csv
item_catalog.csv
item_collision.csv
item_option.csv
item_shop.csv
item_mapping.csv
```

Mỗi file có source ID, tên, giá trị gốc và trạng thái import.

### Đợt 1 - Migration quái

Thay seed hiện tại:

- `monster_bases`;
- `monster_spawns`;
- `monster_bosses`;
- map relation.

Trường bắt buộc:

- stable source ID;
- tên;
- HP;
- level;
- EXP;
- speed;
- damage;
- aggro;
- attack range;
- respawn;
- sprite key;
- boss flag;
- fly/ground kind;
- map spawn.

Giữ migration idempotent và ON CONFLICT cho base/spawn.

### Đợt 2 - Rewrite Go

Viết lại:

- `Bases` seed;
- `Spawns`;
- base lookup;
- spawn loading;
- boss flag;
- respawn;
- aggregate HP/damage;
- map spawn Y.

Ưu tiên đọc DB thay vì static array sau khi migration đồng bộ.

Fallback không được dùng seed cũ. Nếu DB không có quái:

- trả lỗi rõ;
- không spawn silently;
- không spawn 18 quái cũ.

### Đợt 3 - Rewrite client

Viết lại:

- `MonsterSpriteDef`;
- `Monster.apply`;
- sheet animation loader;
- ground/flying anchor;
- HP bar;
- boss label;
- respawn overlay;
- lobby/player state.

Cần tài nguyên sheet mới hoặc ánh xạ sang sprite hiện có. Không ghi đè sprite
offline vào các key đang dùng nếu kích thước và animation khác.

Mỗi quái offline cần:

- idle;
- run;
- attack;
- hit;
- death;
- fly/ground metadata;
- frame width/height;
- anchor X/Y;
- scale.

Quái không có sheet mới sẽ bị đánh dấu thiếu tài nguyên và không được seed vô
tính đến khi asset mapping hoàn tất.

### Đợt 4 - Spawn và collision

Với 149 map mới:

- tạo spawn list offline;
- recalculate Y theo surface của map mới;
- quái bay spawn bằng surface Y + altitude;
- quái đất spawn trên top hitbox;
- boss dùng zone riêng;
- remove spawn trong nhà/instance nếu dữ liệu không hợp lệ.

Spawn X/Y không được copy nguyên nếu game map mới có kích thước khác.

---

## 4. Quy tắc gộp item

### 4.0 Nguồn code và asset item

**Source offline:**

- SQL `item_template`: ID, type, gender, name, description, icon ID, part,
  upgradable, power require, gold/gem, head/body/leg.
- SQL `item_option_template`: option/chỉ số.
- SQL `item_shop`, `item_shop_option`: giá và option shop.
- SQL `type_item`: tên type.
- Jar: `com.girlkun.models.Template$ItemTemplate`,
  `com.girlkun.models.item.Item`, `ItemManager` nếu tồn tại.
- Asset: `src\data\girlkun\res\x1 in jar\img\`, `SmallImage\`,
  `mainImage\` và `src\data\girlkun\res\girlkun75.txt`.

Người triển khai chạy kiểm tra:

```powershell
cd D:\Projects\Sources\Nro-Offline_src
jar tf src\dist\mad.jar | Select-String 'item|Item'
javap -classpath src\dist\mad.jar -p com.girlkun.models.Template`$ItemTemplate
javap -classpath src\dist\mad.jar -p com.girlkun.models.item.Item
```

**Source hiện giữ làm catalog bổ sung:**

- [ItemUtility.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/item/ItemUtility.java):
  parser item, type, planet và stat.
- [ItemData.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/item/ItemData.java):
  catalog tĩnh đeo lưng/huy hiệu/aura.
- [Item.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/item/Item.java):
  model inventory hiện tại.
- [ItemSeedData.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/game/item/seed/ItemSeedData.java):
  seed item đang dùng và seed trần/cũ.
- [ItemApi.java](/D:/Projects/Sources/dragonball/frontend/ngoc-rong-online/core/src/main/java/dragonball/api/item/ItemApi.java):
  API load inventory/item.
- API gateway/item service/queue item service trong backend:
  adapter và persistence hiện tại.

### 4.0.1 Một cơ chế item thống nhất

Sau migration:

- Offline và item hiện không được giữ hai đường tạo `new Item(...)` độc lập.
- Tất cả item đều chạy qua `ItemCatalogRegistry`.
- Mỗi item có `target_code` bất biến, `source`, `source_id`, `type`, `planet`,
  `icon`, `description`, `stats`, `option`, `shop` và `requirements`.
- `ItemUtility` chỉ giữ adapter convert/lookup, không giữ từng map item thủ công.
- `ItemData` static chỉ được dùng làm seed migration đầu tiên hoặc test fixture,
  không là runtime catalog thứ hai.
- API/database là nguồn dữ liệu runtime; asset path là metadata của catalog.

Tất cả collision trùng item phải được ghi trong `item_mapping.csv` và giải quyết
theo state trong database trước khi code được merge.

### 4.1 Không thay ID item hiện tại

- Giữ toàn bộ item source hiện;
- Source offline dùng `item_template.id`;
- Tạo target item ID nội bộ khác với offline ID nếu ID trùng.
- Bảng mapping:

```text
offline_item_id -> target_item_id
target_item_code -> unique code
```

Không dùng số ID làm khóa duy nhất nếu hai hệ thống có item khác nhau tại cùng ID.

### 4.2 Merge policy

Khi tên hoặc code trùng:

1. Giữ item hiện tại nếu logic/stat/asset đã hoàn chỉnh.
2. Thêm metadata offline nếu hữu ích.
3. Ghi conflict để người chơi không mất vật phẩm.
4. Không ghi đè name/description/asset hiện tại chỉ theo thứ tự import.

Khi item offline chưa có:

- tạo bản ghi mới;
- chuyển type/planet/gender;
- chuyển icon;
- chuyển option;
- chuyển shop price;
- chuyển requirement.

### 4.3 Mapping type

Ánh xạ `type_item` sang `ItemType` hiện tại:

- Áo, quần, găng, giày;
- Rada;
- Cải trang/avatar;
- Đậu thần;
- Sách kỹ năng;
- Ngọc Rồng;
- Bùa;
- Đá nâng cấp;
- Mảnh đá vụn;
- Vật phẩm nhiệm vụ;
- Vật phẩm đeo;
- Hành trang event/shop.

Các type offline không tồn tại trong client sẽ được thêm enum mới sau khi xác nhận
owner và UI.

Không để `type = 0/1/2/3` chạy bằng magic number ở runtime.

### 4.4 Stats và option

Chuyển:

- power require;
- gold/gem;
- gender;
- planet;
- upgradable;
- head/body/leg;
- item option;
- crystal stars;
- shop options;
- expiration;
- set activation.

Viết test cho các công thức convert. Không copy thẳng giá trị MySQL sang bigint
mà không normalize.

### 4.5 Asset

Offline có ID icon, part và file resource. Source hiện có asset theo tên/path.

Tạo mapping:

- offline icon ID -> target icon path;
- offline item ID -> target item code;
- offline part/head/body/leg -> target sprite config;
- equipment set -> target armor asset per planet.

Không copy toàn bộ `res/girlkun` nếu có trùng asset; merge theo item mapping.

---

## 5. Rewrite API

Viết lại hoặc mở rộng:

- item catalog API;
- item detail;
- inventory hydration;
- equipment stat;
- monster catalog API;
- monster spawn API;
- map monster API;
- boss metadata;
- shop item merge.

Inventory hiện tại không được thay đổi shape ngoài phạm vi bắt buộc:

- giữ backward compatibility;
- thêm field mới nếu cần;
- convert offline item vào DTO hiện tại.

---

## 6. Danh mục cần tạo

Tạo file CSV/SQL mapping thủ công cho review:

### Monster mapping

| Offline ID | Offline name | Target code | Target name | Boss | Sprite | Status |
|---|---|---|---|---|---|---|
| 0 | Mộc nhân | TBD | TBD | false | TBD | pending |
| 1 | Khủng long | TBD | TBD | false | TBD | pending |

Được sinh đầy đủ cho 82 ID.

### Item mapping

| Offline ID | Offline name | Target code | Target name | Type | Planet | Status |
|---|---|---|---|---|---|---|
| 0 | Áo vải 3 lỗ | TBD | TBD | AO | Trái đất | pending |
| 1 | Áo sợi len | TBD | TBD | AO | Namek | pending |

Được sinh đầy đủ cho 504 ID.

---

## 7. Testing

### Quái

- 82 mob template có base record sau migration.
- Không còn 18 quái seed trong production path.
- Boss mapping có review record.
- Mỗi monster sprite có đủ 5 sheet hoặc được đánh dấu.
- Spawn mỗi map nằm trong bounds.
- Ground mob Y khớp top hitbox.
- Flying mob Y không âm.
- Respawn không lặp spawn.
- Boss có flag và HP riêng.
- Realtime snapshot giữ đúng base ID và name.

### Item

- 504 offline item có mapping hoặc conflict record.
- Không trùng target code.
- Không trùng target ID cũ.
- Item source hiện không bị mất.
- Merge không ghi đè item trùng sai logic.
- Cơ số/stat qua item option đúng.
- Rada 12 cấp được ánh xạ đúng.
- Áo/quần/găng/giày 36 mỗi loại không thiếu planet/gender.
- 77 cải trang/avatar có sprite hoặc được đánh dấu.
- Shop/option không mất giá trị.
- Inventory load/save backward compatible.

Build bắt buộc:

```powershell
cd frontend/ngoc-rong-online
.\gradlew.bat clean :core:compileJava :lwjgl3:compileJava --console=plain
```

Backend:

```powershell
cd backend/dragonboy-game-service-go
go test ./...
```

---

## 8. Tiêu chí hoàn thành

- 82 quái offline thay 18 quái cũ.
- Boss được xác định bằng mapping rõ ràng.
- Spawn quái/boss hoạt động với map mới.
- Không còn static array quái cũ trong production Go.
- 504 item offline có bản ghi mapping.
- Item hiện tại vẫn tồn tại và hoạt động.
- Không có item trùng ID/code không được review.
- API catalog và inventory đọc catalog thống nhất.
- Client render quái/item không crash khi asset thiếu.
- Migration chạy lại an toàn.

---

## 9. Rủi ro

| Rủi ro | Giảm thiểu |
|---|---|
| Offline không đánh dấu boss rõ ràng | Tạo boss review table và xác nhận trước seed |
| Asset quái offline và client khác format | Viết sprite importer và metadata, không cắt guess |
| 82 mob có 82 tên nhưng thiếu sprite | Từ chối import asset thiếu với log |
| ID item trùng source hiện | Chỉ dùng mapping và stable code, không ghi đè |
| Item option SQL phức tạp | Convert từng option theo table, có fixture test |
| Shop item khác schema | Tách catalog, shop, option thành 3 bảng |
| Lost item khi migrate inventory | Backward-compatible hydration + dry-run |
| Spawn map mới khác map offline | Recalculate Y theo collision mới |
