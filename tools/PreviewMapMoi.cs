using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;

// Mo phong dung man hinh render: viewport the gioi 1020x610, camera
// dat nhan vat o giua (offsetY cam 0 de doc duoc), ve sky -> nui -> nuicay
// -> nuithap -> terrain (w/2, y=-38) -> sau -> khoi may. Dung cho 3 map
// dai dien: traidat, xayda, namek, moi 2 khung (de/phai).
public static class PreviewMapMoi
{
    static string A = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets";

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

    // Ve theo dung cach ManHinhDoiHoaCuc: skyY=310, nuiY=280, nuicayY=200,
    // nuithapY=130, terrain tai (0,-38) w/2 h/2, viewport 1020x610.
    // camX lay theo playerX de parallax khoi; camOffsetY=0 (giong langaru).
    static void RenderView(string planet, string folder, float playerX, string outPath)
    {
        const float VW = 1020f, VH = 610f;
        using (var sheet = new Bitmap((int)VW, (int)VH, System.Drawing.Imaging.PixelFormat.Format32bppArgb))
        using (var g = Graphics.FromImage(sheet))
        {
            g.InterpolationMode = InterpolationMode.HighQualityBicubic;
            g.PixelOffsetMode = PixelOffsetMode.Half;
            // Sky (255x150, lap 12)
            using (var sky = Nap("hud/giaodienngoai/" + planet + "/sky_" + planet + ".png"))
            using (var nuixa = Nap("hud/giaodienngoai/" + planet + "/nuixa_" + planet + ".png"))
            {
                for (int i = 0; i < 12; i++)
                {
                    g.DrawImage(sky, new RectangleF(i * 255f + playerX * 0.02f, 310f, 255f, 150f), new Rectangle(0, 0, sky.Width, sky.Height), GraphicsUnit.Pixel);
                    g.DrawImage(nuixa, new RectangleF(i * 255f + playerX * 0.02f, 310f, 255f, 150f), new Rectangle(0, 0, nuixa.Width, nuixa.Height), GraphicsUnit.Pixel);
                }
            }
            // Nui (510x170, lap 9)
            using (var nui = Nap("hud/giaodienngoai/" + planet + "/nui_" + planet + ".png"))
            {
                for (int i = 0; i < 9; i++)
                    g.DrawImage(nui, new RectangleF(i * 510f + playerX * 0.05f, 280f, 510f, 170f), new Rectangle(0, 0, nui.Width, nui.Height), GraphicsUnit.Pixel);
            }
            // Nuicay (340x190, lap 12)
            using (var nuicay = Nap("hud/giaodienngoai/" + planet + "/nuicay_" + planet + ".png"))
            {
                for (int i = 0; i < 12; i++)
                    g.DrawImage(nuicay, new RectangleF(i * 340f + playerX * 0.1f, 200f, 340f, 190f), new Rectangle(0, 0, nuicay.Width, nuicay.Height), GraphicsUnit.Pixel);
            }
            // Nuithap (340x190, lap 10)
            using (var nuithap = Nap("hud/giaodienngoai/" + planet + "/nuithap_" + planet + ".png"))
            {
                for (int i = 0; i < 10; i++)
                    g.DrawImage(nuithap, new RectangleF(i * 340f + playerX * 0.2f, 130f, 340f, 190f), new Rectangle(0, 0, nuithap.Width, nuithap.Height), GraphicsUnit.Pixel);
            }
            // Terrain + sau (w/2, h/2, goc 0,-38)
            using (var terr = Nap("map/" + planet + "/" + folder + "/map" + folder + ".png"))
            using (var sau = Nap("map/" + planet + "/" + folder + "/map" + folder + "sau.png"))
            {
                g.DrawImage(terr, new RectangleF(0f, 0f, terr.Width / 2f, terr.Height / 2f), new Rectangle(0, 0, terr.Width, terr.Height), GraphicsUnit.Pixel);
                g.DrawImage(sau, new RectangleF(0f, 0f, sau.Width / 2f, sau.Height / 2f), new Rectangle(0, 0, sau.Width, sau.Height), GraphicsUnit.Pixel);
            }
            // Khoi may (287x200, lap 14, scroll co dinh)
            using (var khoi = Nap("hieuung/hieuungmap/khoimay.png"))
            {
                for (int i = 0; i < 14; i++)
                    g.DrawImage(khoi, new RectangleF(i * 287f - 120f, -38f, 287f, 200f), new Rectangle(0, 0, khoi.Width, khoi.Height), GraphicsUnit.Pixel);
            }
            // Crop viewport 1020x610 tai playerX-510..playerX+510, y 0..610
            // (terrain y=-38 -> day viewport o -38; dung crop theo cam de
            //  khong mat day dat; chi lay 1020x610 tu khung toan map).
            // Don gian: ve lai cung khung vao bitmap 1272x610 roi crop.
            sheet.Save(outPath + ".full.png");
        }
    }

    // Phuong thuc dung cho preview: render toan map 1272x1008 roi cat
    // viewport 1020x610 tai (playerX-510, 0).
    static void Preview(string planet, string folder, float playerX, string outPath)
    {
        // Canvas GDI+: y xuong duoi. Game: y len tren, terrain ve tai (0,-38)
        // co w/2 x h/2 (1008px). Canvas 1272x1008: yCanvas = H - (worldY + 38).
        // Viewport 1020x610 tai cam (playerX-510, 0..610).
        const int W = 1272, H = 1008;
        using (var sheet = new Bitmap(W, H, System.Drawing.Imaging.PixelFormat.Format32bppArgb))
        using (var g = Graphics.FromImage(sheet))
        {
            g.InterpolationMode = InterpolationMode.HighQualityBicubic;
            g.PixelOffsetMode = PixelOffsetMode.Half;
            g.Clear(Color.FromArgb(25, 176, 248));
            // Dung y het ManHinhLangAru / ManHinhDoiHoaCuc:
            // rect xanh (25,176,248) o world y=300..1100; camOffsetY=0.
            using (var brushXanh = new SolidBrush(Color.FromArgb(25, 176, 248)))
                g.FillRectangle(brushXanh, 0, H - (300f + 38f + 800f), W, 800);
            // Seamless strip: 1 dai = anh goc + ban lat ngang. Ve day dai voi
            // dung kich thuoc gap doi o goc (sky 510x150, nui 1020x170,
            // nuicay 680x190, nuithap 680x190) va neo day nhu goc
            // (310, 280, 200, 130). Lap dai la khong con duong noi o bien.
            using (var sky = Nap("hud/giaodienngoai/" + planet + "/sky_" + planet + "_seamless.png"))
                for (int i = 0; i < 3; i++)
                    g.DrawImage(sky, new RectangleF(i * 510f, H - (310f + 38f + 150f), 510f, 150f), new Rectangle(0, 0, sky.Width, sky.Height), GraphicsUnit.Pixel);
            using (var nuixa = Nap("hud/giaodienngoai/" + planet + "/nuixa_" + planet + "_seamless.png"))
                for (int i = 0; i < 3; i++)
                    g.DrawImage(nuixa, new RectangleF(i * 510f, H - (310f + 38f + 150f), 510f, 150f), new Rectangle(0, 0, nuixa.Width, nuixa.Height), GraphicsUnit.Pixel);
            // Nui (neo day world y=280)
            using (var nui = Nap("hud/giaodienngoai/" + planet + "/nui_" + planet + "_seamless.png"))
                for (int i = 0; i < 2; i++)
                    g.DrawImage(nui, new RectangleF(i * 1020f, H - (280f + 38f + 170f), 1020f, 170f), new Rectangle(0, 0, nui.Width, nui.Height), GraphicsUnit.Pixel);
            // Nuicay (neo day world y=200)
            using (var nuicay = Nap("hud/giaodienngoai/" + planet + "/nuicay_" + planet + "_seamless.png"))
                for (int i = 0; i < 3; i++)
                    g.DrawImage(nuicay, new RectangleF(i * 680f, H - (200f + 38f + 190f), 680f, 190f), new Rectangle(0, 0, nuicay.Width, nuicay.Height), GraphicsUnit.Pixel);
            // Rect xanh (22,118,21) o nuiY-100 .. nuiY (nuiY=200) nhu goc.
            using (var brushNuicay = new SolidBrush(Color.FromArgb(22, 118, 21)))
                g.FillRectangle(brushNuicay, 0, H - (200f + 38f), W, 100);
            // Nuithap (neo day world y=130)
            using (var nuithap = Nap("hud/giaodienngoai/" + planet + "/nuithap_" + planet + "_seamless.png"))
                for (int i = 0; i < 3; i++)
                    g.DrawImage(nuithap, new RectangleF(i * 680f, H - (130f + 38f + 190f), 680f, 190f), new Rectangle(0, 0, nuithap.Width, nuithap.Height), GraphicsUnit.Pixel);
            // Rect xanh (23,94,28) o nuiTY-500 .. nuiTY (nuiTY=130): world
            // -370..130 -> canvas H-(130+38)=840 .. 1340 (cat boi canvas).
            using (var brushNuithap = new SolidBrush(Color.FromArgb(23, 94, 28)))
                g.FillRectangle(brushNuithap, 0, H - (130f + 38f), W, 500);
            // Terrain + sau: ve tai canvas (0, 0) 1272x1008, day dat tai
            // world y=175 tuong ung canvas y = H - (175+38) = 795.
            using (var terr = Nap("map/" + planet + "/" + folder + "/map" + folder + ".png"))
            using (var sau = Nap("map/" + planet + "/" + folder + "/map" + folder + "sau.png"))
            {
                g.DrawImage(terr, new RectangleF(0f, 0f, terr.Width / 2f, terr.Height / 2f), new Rectangle(0, 0, terr.Width, terr.Height), GraphicsUnit.Pixel);
                g.DrawImage(sau, new RectangleF(0f, 0f, sau.Width / 2f, sau.Height / 2f), new Rectangle(0, 0, sau.Width, sau.Height), GraphicsUnit.Pixel);
            }
            // Khoi may: dai seamless (goc + lat ngang), ve gap doi nhu goc
            // (574x178 tai world y=-38 -> canvas 0..178).
            using (var khoi = Nap("hieuung/hieuungmap/khoimay_seamless.png"))
                for (int i = 0; i < 3; i++)
                    g.DrawImage(khoi, new RectangleF(i * 574f, H - (-38f + 38f + 178f), 574f, 178f), new Rectangle(0, 0, khoi.Width, khoi.Height), GraphicsUnit.Pixel);
            // Crop viewport 1020x610: world y 0..610 -> canvas y = H-610-38 .. H-38
            int cx = Math.Max(0, Math.Min(W - 1020, (int)(playerX - 510)));
            using (var crop = sheet.Clone(new Rectangle(cx, H - 610 - 38, 1020, 610), System.Drawing.Imaging.PixelFormat.Format32bppArgb))
            {
                crop.Save(outPath);
            }
        }
        Console.WriteLine("OK " + outPath);
    }

    public static void Main()
    {
        Preview("traidat", "doi_hoacuc_moi", 400f, @"D:\Source\Dragonball\_maptest\preview_1001_trai.png");
        Preview("traidat", "doi_hoacuc_moi", 1400f, @"D:\Source\Dragonball\_maptest\preview_1001_phai.png");
        Preview("xayda", "sa_mac_xayda", 700f, @"D:\Source\Dragonball\_maptest\preview_1009_trai.png");
        Preview("xayda", "sa_mac_xayda", 1600f, @"D:\Source\Dragonball\_maptest\preview_1009_phai.png");
        Preview("namek", "bang_namek", 700f, @"D:\Source\Dragonball\_maptest\preview_1005_trai.png");
        Preview("namek", "bang_namek", 1500f, @"D:\Source\Dragonball\_maptest\preview_1005_phai.png");
    }
}

