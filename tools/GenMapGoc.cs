using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Linq;
using System.Text;

// Sinh terrain "goc" cho 10 map moi: dung tile dat co san trong assets,
// gheo thanh mot anh lon (tren duoi), theo dung cong thuc cua
// ManHinhLangAru / ManHinhDoiHoaCuc: ve bang w/2 x h/2, goc tai (0, -38).
// Chi sinh anh nen (terrain). Hitbox khai bao tay trong Map*.java phai khop
// voi duong nang cua anh: chi doan nong dat lien tuc tu duoi anh len tren
// (chi so cua chon mau theo cot). Cac cot khong phan bien = dat phang.
public static class GenMapGoc
{
    // Mot cot (x, y): y = do cao cua chon so voi cot phang (px trong anh,
    // nhieu cua 48). Rise = 0 -> phang (top = BASE_TOP). Rise = 96 -> chon
    // cao 48px tren the gioi (96/2). x duoc dinh vi bang do chenh, khong
    // phai bang tung cot.
    sealed class Chon
    {
        public float X;           // vi tri cot phan bien (px anh, can thang hang tile 48px)
        public int Rise;  // do cao so voi cot phang (px anh), 0 = phang
    }

    // Hang dat phang: top cua cot phang trong anh. Voi anh cao 2016 ve
    // bang 1008px tai y=-38, hang nay ung voi mat dat the gioi y=127
    // (970 - 1686/2 = 127): ha mat dat xuong 48px the gioi (96px anh =
    // 2 hang tile) so voi 175, de cho cac chon co do cao nho hon 2 hang
    // ma van giu than dat day du. Giong ManHinhLangAru / MapLangAru
    // o do la 175; day la bien the 2 hang cua cung cong thuc.
    const int BASE_TOP = 1686;

    // Tile dung de ve mat dat / than dat / long dat. Thuat toan ve lai
    // cong thuc: o duoi top dung matdat, o tren top 1 tile dung dat, o
    // con lai dung longdat. Nhung tile co trong kho deu la anh vuong
    // trong suot (co dung va phan alpha) nen ve theo thu tu dat -> longdat
    // -> matdat se cho ket qua dung.
    sealed class BoTile
    {
        public string Mat, Dat, Long;
    }

    static string A = Path.Combine(Environment.CurrentDirectory, "frontend", "ngoc-rong-online", "assets");

    static readonly Dictionary<string, BoTile> Planet = BuildPlanet();

    static Dictionary<string, BoTile> BuildPlanet()
    {
        Dictionary<string, BoTile> d = new Dictionary<string, BoTile>();
        d.Add("traidat", new BoTile
        {
            Mat = "map/traidat/chung/dat/matdat_traidat1.png",
            Dat = "map/traidat/chung/dat/dat_traidat1.png",
            Long = "map/traidat/chung/dat/longdat_traidat1.png",
        });
        d.Add("xayda", new BoTile
        {
            Mat = "map/xayda/chung/dat/matdat_xayda1.png",
            Dat = "map/xayda/chung/dat/dat_xayda1.png",
            Long = "map/xayda/chung/dat/longdat_xayda1.png",
        });
        d.Add("namek", new BoTile
        {
            Mat = "hud/giaodienngoai/namek/matdat_namek1.png",
            Dat = "hud/giaodienngoai/namek/dat_namek1.png",
            Long = "hud/giaodienngoai/namek/longdat_namek1.png",
        });
        return d;
    }

    // Mo tile: chi tra ve bitmap, khong thay doi. Tile co san la 96x96,
    // ve bang 48x48 de giong ty le map goc (w/2).
    static Bitmap Nap(string rel)
    {
        return new Bitmap(Path.Combine(A, rel.Replace('/', '\\')));
    }

    // Anh dat (trong suot, chi ve cac cot dat). Tra ve bitmap terrain
    // da ve san de dung lap lai trong thanh sau. Top cua chon la px trong
    // anh (0 = phang). Top nho hon 48 van khong co tile "dat" rieng,
    // chi dung matdat + longdat.
    // Than dat day du xuong day anh: hang top dat, roi lap xen ke
    // dat/longdat cho den H. KHONG de trong suot phan duoi: ban v11
    // day du xuong day la dung, chi co dieu la cac chon cao hon 1 hang
    // (BASE_TOP 1638). Chi dung tile dat/longdat thuan, KHONG dung
    // matdat o hang top nua: Tile matdat_* co san co nua duoi la co moc
    // tren mat dat (2953 pixel xanh trong matdat_traidat1, longdat la 0)
    // - ve no o hang top tao ra mot vach xanh lan khap doan nang. Co
    // thi TrangTriMapMoi gan sau len tren.
    static Bitmap VeAnhDat(int W, int H, List<Chon> chon, BoTile t, Random rnd)
    {
        Bitmap img = new Bitmap(W, H, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
        using (Graphics g = Graphics.FromImage(img))
        {
            g.PixelOffsetMode = PixelOffsetMode.Half;
            Bitmap dat = Nap(t.Dat), lon = Nap(t.Long);
            for (int x = 0; x < W; x += 48)
            {
                int top = TopTaiCot(x, chon);
                int hang = 0;
                for (int y = top; y < H; y += 48, hang++)
                {
                    Bitmap tile = (hang % 2 == 0) ? dat : lon;
                    g.DrawImage(tile, new Rectangle(x, y, 48, 48), new Rectangle(0, 0, tile.Width, tile.Height), GraphicsUnit.Pixel);
                }
            }
            dat.Dispose(); lon.Dispose();
        }
        return img;
    }

    // Top chon tai x: bang top cua chon gan nhat ben trai (co X <= x).
    // Mot cot phan bien chi thay doi khi x vuot qua X cua chon do.
    static int TopTaiCot(int x, List<Chon> chon)
    {
        int rise = 0;
        foreach (var c in chon) { if (x >= c.X) rise = c.Rise; }
        return BASE_TOP - rise;
    }

    static void VeVach(Graphics g, float x, int top, int H, string planet)
    {
        // Ve vach cua cot phan bien de cot sau hien ra nhu mot doi nuoc.
        // Neu top < H, vung phia tren top bi trong suot -> chi ve duoi top.
        // Ve bang tile dat cua planet tuong ung de tao cam giac vach do.
        // Ve bang 48px rong (nua anh) de khop ty le ve w/2 cua man hinh.
        // Namek khong co doc_namek.png nen dung tile dat Namek thay.
        string docFile = "map/traidat/chung/dat/doc_traidat.png";
        if (planet == "xayda") docFile = "map/xayda/chung/dat/doc_xayda.png";
        else if (planet == "namek") docFile = "hud/giaodienngoai/namek/dat_namek1.png";
        Bitmap doc = Nap(docFile);
        try
        {
            // Vach day du xuong day anh, giong than dat cua anh truoc.
            for (int y = top; y < H; y += 48)
            {
                g.DrawImage(doc, new Rectangle((int)x, y, 48, 48), new Rectangle(0, 0, doc.Width, doc.Height), GraphicsUnit.Pixel);
            }
        }
        finally { doc.Dispose(); }
    }

    // Sinh anh dat + anh sau (anh dat + vach + anh trang tri o sau).
    // Thanh sau la anh dat + vach cua cac cot phan bien, giong
    // maparusau.png / doihoacucsau.png.
    static void SinhMotMap(string tenFolder, int W, int H, List<Chon> chon, string planet)
    {
        string dir = Path.Combine(A, "map", planet, tenFolder);
        Directory.CreateDirectory(dir);
        BoTile t = Planet[planet];
        Bitmap dat = VeAnhDat(W, H, chon, t, new Random(42));
        dat.Save(Path.Combine(dir, "map" + tenFolder + ".png"));
        // Anh sau: CHUC CHI vach cua cac cot phan bien, khong ve lai nen
        // dat. Giong maparusau.png (chi co vach, trong suot o phan con
        // lai). Neu clone anh dat thi vach bi ve tren nen dat va lap lai
        // mot loi "tuong dat" do trong PreviewMapMoi (ve sau len tren
        // truoc).
        Bitmap sau = new Bitmap(W, H, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
        using (Graphics g = Graphics.FromImage(sau))
        {
            foreach (var c in chon) VeVach(g, c.X, BASE_TOP - c.Rise, H, planet);
        }
        sau.Save(Path.Combine(dir, "map" + tenFolder + "sau.png"));
        dat.Dispose(); sau.Dispose();
        Console.WriteLine("OK " + planet + "/" + tenFolder + " " + W + "x" + H + " chon=" + chon.Count);
    }

    public static void Main(string[] args)
    {
        // Cac map: (tenFolder, planet, W, H, danh sach chon)
        // Rise = px trong anh (0 = phang). H luon = 2016 nhu maparu.
        // Top 96 = chon cao 2 hang (48px tren man hinh), 192 = 4 hang, v.v.
        // Chon 96 la ban chat cua duong nang (mot hang do) - thay vi 48.
        // X phan bien can nam tren luoi 48px de khop cot tile va hitbox
        // sau khi thu nho anh 1/2 (x the gioi = chon.X / 2).
        SinhMotMap("doi_hoacuc_moi", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 528, Rise = 96 },
            new Chon{ X = 1200, Rise = 192 },
            new Chon{ X = 1824, Rise = 96 },
        }, "traidat");
        SinhMotMap("rung_xanh", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 672, Rise = 96 },
            new Chon{ X = 1632, Rise = 192 },
            new Chon{ X = 2112, Rise = 96 },
        }, "traidat");
        SinhMotMap("dong_cua", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 432, Rise = 96 },
            new Chon{ X = 1104, Rise = 192 },
            new Chon{ X = 1920, Rise = 96 },
        }, "xayda");
        SinhMotMap("cao_nguyen_xayda", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 720, Rise = 96 },
            new Chon{ X = 1536, Rise = 288 },
            new Chon{ X = 2112, Rise = 96 },
        }, "xayda");
        SinhMotMap("bang_namek", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 480, Rise = 96 },
            new Chon{ X = 1344, Rise = 192 },
            new Chon{ X = 2016, Rise = 96 },
        }, "namek");
        SinhMotMap("son_dong_namek", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 624, Rise = 96 },
            new Chon{ X = 1440, Rise = 288 },
            new Chon{ X = 2064, Rise = 96 },
        }, "namek");
        SinhMotMap("doi_mo_traidat", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 528, Rise = 96 },
            new Chon{ X = 1296, Rise = 192 },
            new Chon{ X = 1968, Rise = 96 },
        }, "traidat");
        SinhMotMap("ruong_lua", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 480, Rise = 96 },
            new Chon{ X = 1152, Rise = 192 },
            new Chon{ X = 1872, Rise = 96 },
        }, "traidat");
        SinhMotMap("sa_mac_xayda", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 624, Rise = 96 },
            new Chon{ X = 1392, Rise = 192 },
            new Chon{ X = 2064, Rise = 96 },
        }, "xayda");
        SinhMotMap("do_dong_bang", 2544, 2016, new List<Chon>
        {
            new Chon{ X = 528, Rise = 96 },
            new Chon{ X = 1296, Rise = 288 },
            new Chon{ X = 2016, Rise = 96 },
        }, "namek");
        Console.WriteLine("Done.");
    }
}

