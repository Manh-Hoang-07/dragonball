using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Linq;

// Them lop bang tuyet cho 2 map Namek (bang_namek, do_dong_bang):
// - Mat dat hang top duoc ve lai bang tile matdat_namek* (co san) roi phu
//   1 lop trang ban kinh 1px de tao cam giac tuyet; cac hang duoi van tile Namek.
// - Them vach bang (tile matdat_namek2 lap theo cot phan bien) cho anh sau.
// - Giam do trong suot cua cay Namek? Khong: giu nguyen, chi phu bang tren mat dat.
// Chon theo GenMapGoc.cs (TopTaiCot). W=2544 H=2016 BASE_TOP=1686.
public static class BangNamek
{
    const int W = 2544, H = 2016, BASE_TOP = 1686;
    static string A = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets";

    sealed class Chon { public float X; public int Rise; }
    static Chon C(float x, int rise) { return new Chon { X = x, Rise = rise }; }

    static Dictionary<string, List<Chon>> Chons = new Dictionary<string, List<Chon>>()
    {
        { "bang_namek", new List<Chon>{ C(480,96), C(1300,192), C(2000,96) } },
        { "do_dong_bang", new List<Chon>{ C(500,96), C(1250,288), C(2000,96) } },
    };

    static int TopTai(float x, List<Chon> chon)
    {
        int rise = 0;
        foreach (var c in chon) if (x >= c.X) rise = c.Rise;
        return BASE_TOP - rise;
    }

    static Bitmap Nap(string rel)
    {
        using (var fs = new FileStream(Path.Combine(A, rel.Replace('/', '\\')), FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var src = new Bitmap(fs))
        {
            var bmp = new Bitmap(src.Width, src.Height, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(bmp)) { g.DrawImage(src, 0, 0); }
            return bmp;
        }
    }

    // Phu tuyet tren 1 hang mat dat: ve tile matdat_namek* roi pha trang
    // bang lop SolidBrush alpha 0.45 de khong mat hoan toan texture goc.
    static void PhuBang(Graphics g, float x, int y, Bitmap tile)
    {
        g.DrawImage(tile, new Rectangle((int)x, y, 48, 48), new Rectangle(0, 0, tile.Width, tile.Height), GraphicsUnit.Pixel);
        using (var brush = new SolidBrush(Color.FromArgb(115, 235, 245, 255)))
        using (var pen = new Pen(Color.FromArgb(115, 255, 255, 255)))
        {
            g.FillRectangle(brush, x, y, 48, 48);
        }
    }

    static void Gan(string folder, bool sau)
    {
        string dir = Path.Combine(A, "map", "namek", folder);
        string path = Path.Combine(dir, "map" + folder + (sau ? "sau" : "") + ".png");
        string tmp = path + ".tmp.png";
        var chon = Chons[folder];
        var rnd = new Random(7);
        using (var fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var src = new Bitmap(fs))
        {
            var bmp = new Bitmap(src.Width, src.Height, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(bmp)) { g.DrawImage(src, 0, 0); }
            using (var g = Graphics.FromImage(bmp))
            {
                g.InterpolationMode = InterpolationMode.HighQualityBicubic;
                g.PixelOffsetMode = PixelOffsetMode.Half;
                // Tile matdat Namek co san (1..5), chon ngau nhien theo cot.
                var mats = new[] { "hud/giaodienngoai/namek/matdat_namek1.png",
                                   "hud/giaodienngoai/namek/matdat_namek2.png",
                                   "hud/giaodienngoai/namek/matdat_namek3.png",
                                   "hud/giaodienngoai/namek/matdat_namek4.png",
                                   "hud/giaodienngoai/namek/matdat_namek5.png" };
                Bitmap[] tileArr = mats.Select(m => Nap(m)).ToArray();
                Bitmap datTile = Nap("hud/giaodienngoai/namek/dat_namek1.png");
                Bitmap longTile = Nap("hud/giaodienngoai/namek/longdat_namek1.png");
                try
                {
                    // Phu tuyet tren than dat day du xuong day anh: hang
                    // dat, longdat, dat, longdat... de khop GenMapGoc.
                    // Tile matdat_namek* con co co, nen hang top van dung
                    // datTile de tranh vach xanh; bang phu tren ca hai.
                    for (float x = 0; x < W; x += 48f)
                    {
                        int top = TopTai(x, chon);
                        int hang = Math.Max(0, top / 48);
                        int h = 0;
                        for (int y = hang * 48; y < H; y += 48, h++)
                        {
                            Bitmap t = (h % 2 == 0) ? datTile : longTile;
                            g.DrawImage(t, new Rectangle((int)x, y, 48, 48), new Rectangle(0, 0, t.Width, t.Height), GraphicsUnit.Pixel);
                            using (var brush = new SolidBrush(Color.FromArgb(90, 235, 245, 255)))
                                g.FillRectangle(brush, x, y, 48, 48);
                        }
                    }
                    if (sau)
                    {
                        // Vach bang o cot phan bien: day du xuong day
                        // anh, giong than dat (dat/longdat xen ke).
                        foreach (var c in chon)
                        {
                            int top = BASE_TOP - c.Rise;
                            int h = 0;
                            for (int y = top; y < H; y += 48, h++)
                            {
                                Bitmap t = (h % 2 == 0) ? datTile : longTile;
                                g.DrawImage(t, new Rectangle((int)c.X, y, 48, 48), new Rectangle(0, 0, t.Width, t.Height), GraphicsUnit.Pixel);
                                using (var brush = new SolidBrush(Color.FromArgb(110, 235, 245, 255)))
                                    g.FillRectangle(brush, c.X, y, 48, 48);
                            }
                        }
                    }
                }
                finally
                {
                    foreach (var t in tileArr) t.Dispose();
                    datTile.Dispose(); longTile.Dispose();
                }
            }
            bmp.Save(tmp);
            bmp.Dispose();
        }
        File.Copy(tmp, path, true);
        File.Delete(tmp);
        Console.WriteLine("OK namek/" + folder + (sau ? "sau" : "") + " bang");
    }

    public static void Main()
    {
        Gan("bang_namek", false);
        Gan("bang_namek", true);
        Gan("do_dong_bang", false);
        Gan("do_dong_bang", true);
        Console.WriteLine("Done.");
    }
}
