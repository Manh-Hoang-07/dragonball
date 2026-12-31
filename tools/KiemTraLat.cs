using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Drawing.Imaging;
using System.IO;

public static class KiemTraLat
{
    static void Dump(string label, Bitmap b, int y)
    {
        Console.Write(label + ": ");
        for (int x = 0; x < b.Width; x++)
        {
            Color c = b.GetPixel(x, y);
            Console.Write("[" + x + "] R" + c.R + " G" + c.G + " B" + c.B + " A" + c.A + "  ");
        }
        Console.WriteLine();
    }

    public static void Main()
    {
        // Test 1: source rect am (nghi lat) voi bitmap 4x1: do, xanh, vang, do-cam
        using (var src = new Bitmap(4, 1, PixelFormat.Format32bppArgb))
        {
            src.SetPixel(0, 0, Color.FromArgb(255, 255, 0, 0));      // do
            src.SetPixel(1, 0, Color.FromArgb(255, 0, 200, 0));      // xanh
            src.SetPixel(2, 0, Color.FromArgb(255, 255, 255, 0));    // vang
            src.SetPixel(3, 0, Color.FromArgb(255, 255, 128, 0));    // cam
            using (var dst = new Bitmap(8, 1, PixelFormat.Format32bppArgb))
            using (var g = Graphics.FromImage(dst))
            {
                g.InterpolationMode = InterpolationMode.NearestNeighbor;
                g.PixelOffsetMode = PixelOffsetMode.Half;
                g.Clear(Color.Black);
                // o 0: binh thuong
                g.DrawImage(src, new RectangleF(0, 0, 4, 1), new Rectangle(0, 0, 4, 1), GraphicsUnit.Pixel);
                // o 1: source rect am -> du kien lat ngang
                g.DrawImage(src, new RectangleF(4, 0, 4, 1), new Rectangle(4, 0, -4, 1), GraphicsUnit.Pixel);
                Dump("ngam-src", dst, 0);
            }
        }

        // Test 2: dest rect am
        using (var src = new Bitmap(4, 1, PixelFormat.Format32bppArgb))
        {
            src.SetPixel(0, 0, Color.FromArgb(255, 255, 0, 0));
            src.SetPixel(1, 0, Color.FromArgb(255, 0, 200, 0));
            src.SetPixel(2, 0, Color.FromArgb(255, 255, 255, 0));
            src.SetPixel(3, 0, Color.FromArgb(255, 128, 0, 0));
            using (var dst = new Bitmap(8, 1, PixelFormat.Format32bppArgb))
            using (var g = Graphics.FromImage(dst))
            {
                g.InterpolationMode = InterpolationMode.NearestNeighbor;
                g.PixelOffsetMode = PixelOffsetMode.Half;
                g.Clear(Color.Black);
                g.DrawImage(src, new RectangleF(0, 0, 4, 1), new Rectangle(0, 0, 4, 1), GraphicsUnit.Pixel);
                g.DrawImage(src, new RectangleF(8, 0, -4, 1), new Rectangle(0, 0, 4, 1), GraphicsUnit.Pixel);
                Dump("am-dest", dst, 0);
            }
        }

        // Kich thuoc tu nhien cua 5 texture nen x 3 hanh tinh
        string baseDir = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hud\giaodienngoai";
        foreach (string planet in new string[] { "traidat", "xayda", "namek" })
        {
            foreach (string kind in new string[] { "sky", "nuixa", "nui", "nuicay", "nuithap" })
            {
                string p = Path.Combine(baseDir, planet, kind + "_" + planet + ".png");
                using (var fs = new FileStream(p, FileMode.Open, FileAccess.Read, FileShare.Read))
                using (var img = Image.FromStream(fs))
                    Console.WriteLine(kind + "_" + planet + ".png " + img.Width + "x" + img.Height);
            }
        }

        // Profile alpha cot trai/phai cho nui_namek va nuicay_namek: o hang nao alpha<255?
        foreach (string f in new string[] { "nui_namek.png", "nuicay_namek.png" })
        {
            using (var fs = new FileStream(Path.Combine(baseDir, "namek", f), FileMode.Open, FileAccess.Read, FileShare.Read))
            using (var src = new Bitmap(fs))
            {
                int W = src.Width, H = src.Height;
                string rangesL = "", rangesR = "";
                bool inL = false, inR = false; int startL = 0, startR = 0;
                for (int y = 0; y < H; y++)
                {
                    bool aL = src.GetPixel(0, y).A < 255, aR = src.GetPixel(W - 1, y).A < 255;
                    if (aL && !inL) { inL = true; startL = y; }
                    if (!aL && inL) { inL = false; rangesL += startL + "-" + (y - 1) + " "; }
                    if (aR && !inR) { inR = true; startR = y; }
                    if (!aR && inR) { inR = false; rangesR += startR + "-" + (y - 1) + " "; }
                }
                if (inL) rangesL += startL + "-" + (H - 1);
                if (inR) rangesR += startR + "-" + (H - 1);
                Console.WriteLine(f + " cotTrai alpha<255 o hang: " + rangesL + " | cotPhai: " + rangesR);
                Console.WriteLine("   y=H/2 trai=" + src.GetPixel(0, H / 2) + " phai=" + src.GetPixel(W - 1, H / 2));
            }
        }
    }
}
