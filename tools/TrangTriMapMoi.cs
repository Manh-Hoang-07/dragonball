using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Linq;
using System.Text;

// Gắn cỏ cây/hoa lá lên 10 ảnh terrain đã sinh, giống maparu.png:
// - Trang trí "trước": cỏ (cayco*) + cây nhỏ + hoa lá (caydau*) vẽ NGAY TRÊN
//   mặt đất, neo đáy vào top đất (top = BASE_TOP - rise của cột gần nhất).
//   Cây lớn (caycoi*, nhacua) vẽ TRÊN ảnh chính nhưng đáy neo ở top đất -
//   nhân vật đứng sau chúng như ở maparu.
// - Trang trí "sau" (mapXsau.png): bản sao + thêm vài cây cỏ ở sau nhân vật.
// - Các ô đất được chọn ngẫu nhiên có kiểm soát (seed cố định) để không tràn
//   như ManHinhMapTile (mặc định chỉ 6 cây/nhà cho toàn map).
// Tỉ lệ: ảnh 2544x2016 vẽ w/2 nên mọi thứ vẽ ở kích thước gốc * 1.0, đáy ở
// y = top trong ảnh (thế giới y = 175 + rise/2).
public static class TrangTriMapMoi
{
    const int W = 2544, H = 2016, BASE_TOP = 1686;
    static string A = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets";

    sealed class Chon { public float X; public int Rise; }
    sealed class Item { public string File; public float Scale; public float X; public int? Rise; }

    static Dictionary<string, List<Chon>> Chons = new Dictionary<string, List<Chon>>()
    {
        { "doi_hoacuc_moi", new List<Chon>{ C(500,96), C(1200,192), C(1800,96) } },
        { "rung_xanh", new List<Chon>{ C(640,96), C(1600,192), C(2100,96) } },
        { "dong_cua", new List<Chon>{ C(400,96), C(1100,192), C(1900,96) } },
        { "cao_nguyen_xayda", new List<Chon>{ C(700,96), C(1500,288), C(2100,96) } },
        { "bang_namek", new List<Chon>{ C(480,96), C(1300,192), C(2000,96) } },
        { "son_dong_namek", new List<Chon>{ C(600,96), C(1400,288), C(2050,96) } },
        { "doi_mo_traidat", new List<Chon>{ C(520,96), C(1250,192), C(1950,96) } },
        { "ruong_lua", new List<Chon>{ C(450,96), C(1150,192), C(1850,96) } },
        { "sa_mac_xayda", new List<Chon>{ C(580,96), C(1350,192), C(2050,96) } },
        { "do_dong_bang", new List<Chon>{ C(500,96), C(1250,288), C(2000,96) } },
    };
    static Chon C(float x, int rise) { return new Chon { X = x, Rise = rise }; }

    static int TopTai(float x, List<Chon> chon)
    {
        int rise = 0;
        foreach (var c in chon) if (x >= c.X) rise = c.Rise;
        return BASE_TOP - rise;
    }

    static Bitmap Nap(string rel) { return new Bitmap(Path.Combine(A, rel.Replace('/', '\\'))); }

    static void Ve(Graphics g, string file, float x, float scale, int top)
    {
        Bitmap b = Nap(file);
        try
        {
            float w = b.Width * scale, h = b.Height * scale;
            // Đáy sprite bám vào top đất (top = y của mặt đất trong ảnh).
            g.DrawImage(b, new RectangleF(x - w / 2f, top - h + 6f, w, h),
                new Rectangle(0, 0, b.Width, b.Height), GraphicsUnit.Pixel);
        }
        finally { b.Dispose(); }
    }

    // Danh sách trang trí theo planet. Cỏ lặp theo bước x, cây/nhà rải theo vị trí.
    static List<Item> TrangTriCua(string planet, string folder)
    {
        var list = new List<Item>();
        if (planet == "traidat")
        {
            list.Add(new Item { File = "map/traidat/chung/cayco/cayco3_traidat.png", Scale = 0.55f, X = 0 });
            list.Add(new Item { File = "map/traidat/chung/cayco/cayco5_traidat.png", Scale = 0.5f, X = 1 });
            list.Add(new Item { File = "map/traidat/chung/caycoi/caycoi1_traidat.png", Scale = 0.55f, X = 260 });
            list.Add(new Item { File = "map/traidat/chung/caycoi/caycoi2_traidat.png", Scale = 0.7f, X = 520 });
            list.Add(new Item { File = "map/traidat/chung/trangtri/caydau4.png", Scale = 0.7f, X = 860 });
            list.Add(new Item { File = "map/traidat/chung/trangtri/caydau2.png", Scale = 0.7f, X = 1250 });
            list.Add(new Item { File = "map/traidat/chung/caycoi/caycoi1_traidat.png", Scale = 0.6f, X = 1600 });
            list.Add(new Item { File = "map/traidat/chung/caycoi/caycoi2_traidat.png", Scale = 0.75f, X = 1950 });
            list.Add(new Item { File = "map/traidat/chung/trangtri/caydau1.png", Scale = 0.65f, X = 2300 });
        }
        else if (planet == "xayda")
        {
            list.Add(new Item { File = "map/xayda/chung/cayco/cayco1_xayda.png", Scale = 0.5f, X = 0 });
            list.Add(new Item { File = "map/xayda/chung/caycoi/caycoi1_xayda.png", Scale = 0.55f, X = 300 });
            list.Add(new Item { File = "map/xayda/chung/caycoi/caycoi2_xayda.png", Scale = 0.8f, X = 520 });
            list.Add(new Item { File = "map/xayda/chung/trangtri/caydau1.png", Scale = 0.7f, X = 900 });
            list.Add(new Item { File = "map/xayda/chung/trangtri/caydau3.png", Scale = 0.7f, X = 1400 });
            list.Add(new Item { File = "map/xayda/chung/caycoi/caycoi1_xayda.png", Scale = 0.6f, X = 1800 });
            list.Add(new Item { File = "map/xayda/chung/caycoi/caycoi2_xayda.png", Scale = 0.85f, X = 2200 });
            list.Add(new Item { File = "map/xayda/chung/trangtri/caydau2.png", Scale = 0.65f, X = 2450 });
        }
        else // namek
        {
            list.Add(new Item { File = "map/namek/371.png", Scale = 0.4f, X = 0 });
            list.Add(new Item { File = "map/namek/372.png", Scale = 0.65f, X = 560 });
            list.Add(new Item { File = "map/namek/373.png", Scale = 0.7f, X = 880 });
            list.Add(new Item { File = "map/namek/374.png", Scale = 0.75f, X = 1300 });
            list.Add(new Item { File = "map/namek/375.png", Scale = 0.8f, X = 1700 });
            list.Add(new Item { File = "map/namek/376.png", Scale = 0.85f, X = 2100 });
            list.Add(new Item { File = "map/namek/377.png", Scale = 0.9f, X = 2300 });
        }
        return list;
    }

    static void Gan(string planet, string folder)
    {
        string dir = Path.Combine(A, "map", planet, folder);
        string truoc = Path.Combine(dir, "map" + folder + ".png");
        string sau = Path.Combine(dir, "map" + folder + "sau.png");
        var chon = Chons[folder];
        var items = TrangTriCua(planet, folder);
        var rnd = new Random(42);
        // Chi gan trang tri len anh truoc. Anh sau CHI la vach cua cot
        // phan bien (nhu maparusau.png); gan cay co tren sau se tao
        // mot lop nua bi che, lam man hinh nang hon.
        foreach (var path in new[] { truoc })
        {
            string tmp = path + ".tmp.png";
            // Doc qua FileStream rieng, ve vao bitmap moi (Format32bppArgb),
            // save ra file tam, roi moi doi ten chen file goc.
            using (var fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read))
            using (var src = new Bitmap(fs))
            {
                var bmp = new Bitmap(src.Width, src.Height, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
                using (var g0 = Graphics.FromImage(bmp)) { g0.DrawImage(src, 0, 0); }
                using (var g = Graphics.FromImage(bmp))
                {
                    g.InterpolationMode = InterpolationMode.HighQualityBicubic;
                    g.PixelOffsetMode = PixelOffsetMode.Half;
                    // 1) Co nen: lap deu tren toan map (buoc 64px, bo qua 1/4 o).
                    var co = items.Where(i => i.X == 0 || i.X == 1).ToArray();
                    int idx = 0;
                    for (float x = 30; x < W - 30; x += 64f)
                    {
                        if (rnd.NextDouble() < 0.25) continue;
                        Ve(g, co[idx % co.Length].File, x, co[idx % co.Length].Scale, TopTai(x, chon));
                        idx++;
                    }
                    // 2) Cay/nha lon: rai tai vi tri co dinh, day neo top dat.
                    foreach (var it in items.Where(i => i.X > 1))
                    {
                        Ve(g, it.File, it.X, it.Scale, TopTai(it.X, chon));
                    }
                }
                bmp.Save(tmp);
                bmp.Dispose();
            }
            File.Copy(tmp, path, true);
            File.Delete(tmp);
        }
        Console.WriteLine("OK " + planet + "/" + folder + " trang tri " + items.Count + " loai");
    }

    public static void Main()
    {
        Gan("traidat", "doi_hoacuc_moi");
        Gan("traidat", "rung_xanh");
        Gan("xayda", "dong_cua");
        Gan("xayda", "cao_nguyen_xayda");
        Gan("namek", "bang_namek");
        Gan("namek", "son_dong_namek");
        Gan("traidat", "doi_mo_traidat");
        Gan("traidat", "ruong_lua");
        Gan("xayda", "sa_mac_xayda");
        Gan("namek", "do_dong_bang");
        Console.WriteLine("Done.");
    }
}
