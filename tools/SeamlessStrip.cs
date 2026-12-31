using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.IO;

// Tao ban seamless cho moi texture nen: dải rong 2*W = anh goc + ban lat ngang.
// Ve lap dải nay la khong con duong noi o biên (mep phai cua dải = mep trai
// cua anh goc, dải tiep theo bat dau bang mep trai cua anh goc).
// Ghi vao <kind>_<planet>_seamless.png, giu nguyen file goc.
public static class SeamlessStrip
{
    static string Root = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hud\giaodienngoai\";

    static void Tao(string planet, string kind)
    {
        string srcPath = Root + planet + "\\" + kind + "_" + planet + ".png";
        string dstPath = Root + planet + "\\" + kind + "_" + planet + "_seamless.png";
        Bitmap src;
        using (var fs = new FileStream(srcPath, FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var img = new Bitmap(fs))
        {
            src = new Bitmap(img.Width, img.Height, PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(src)) g.DrawImage(img, 0, 0);
        }
        int W = src.Width, H = src.Height;
        Bitmap dst = new Bitmap(2 * W, H, PixelFormat.Format32bppArgb);
        using (var g = Graphics.FromImage(dst))
        {
            g.InterpolationMode = System.Drawing.Drawing2D.InterpolationMode.NearestNeighbor;
            g.PixelOffsetMode = System.Drawing.Drawing2D.PixelOffsetMode.Half;
            g.Clear(Color.Transparent);
            // Ban goc o nua trai
            g.DrawImage(src, new Rectangle(0, 0, W, H), new Rectangle(0, 0, W, H), GraphicsUnit.Pixel);
            // Ban lat ngang o nua phai: source rect am (da kiem chung: GDI+ lat dung)
            g.DrawImage(src, new Rectangle(W, 0, W, H), new Rectangle(W, 0, -W, H), GraphicsUnit.Pixel);
        }
        using (var fs = new FileStream(dstPath, FileMode.Create, FileAccess.Write, FileShare.None))
        {
            dst.Save(fs, ImageFormat.Png);
        }
        dst.Dispose();
        src.Dispose();
        Console.WriteLine("OK " + kind + "_" + planet + "_seamless.png " + (2 * W) + "x" + H);
    }

    static void TaoKhoi()
    {
        string srcPath = Root + @"..\..\hieuung\hieuungmap\khoimay.png";
        srcPath = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hieuung\hieuungmap\khoimay.png";
        string dstPath = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hieuung\hieuungmap\khoimay_seamless.png";
        Bitmap src;
        using (var fs = new FileStream(srcPath, FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var img = new Bitmap(fs))
        {
            src = new Bitmap(img.Width, img.Height, PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(src)) g.DrawImage(img, 0, 0);
        }
        int W = src.Width, H = src.Height;
        Bitmap dst = new Bitmap(2 * W, H, PixelFormat.Format32bppArgb);
        using (var g = Graphics.FromImage(dst))
        {
            g.InterpolationMode = System.Drawing.Drawing2D.InterpolationMode.NearestNeighbor;
            g.PixelOffsetMode = System.Drawing.Drawing2D.PixelOffsetMode.Half;
            g.Clear(Color.Transparent);
            g.DrawImage(src, new Rectangle(0, 0, W, H), new Rectangle(0, 0, W, H), GraphicsUnit.Pixel);
            g.DrawImage(src, new Rectangle(W, 0, W, H), new Rectangle(W, 0, -W, H), GraphicsUnit.Pixel);
        }
        using (var fs = new FileStream(dstPath, FileMode.Create, FileAccess.Write, FileShare.None))
        {
            dst.Save(fs, ImageFormat.Png);
        }
        dst.Dispose();
        src.Dispose();
        Console.WriteLine("OK khoimay_seamless.png " + (2 * W) + "x" + H);
    }

    public static void Main()
    {
        foreach (string planet in new string[] { "traidat", "xayda", "namek" })
            foreach (string kind in new string[] { "sky", "nuixa", "nui", "nuicay", "nuithap" })
                Tao(planet, kind);
        TaoKhoi();
        Console.WriteLine("Done.");
    }
}
