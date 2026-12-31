using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Drawing.Imaging;
using System.IO;

// Sky Xayda: sky_xayda_old.png (210x120) la cac o mau cuong, lap 255x150
// lo luoi manh. Fix: mirror-tile thanh 510x300, box-blur 5 lan de tan
// vien o, gradient do, may mem wrap-around (x +-510, y +-300) de mep
// tren/duoi va trai/phai khit khi lap 255x150 trong game.
public static class SkyXaydaMoi
{
    static string SRC = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hud\giaodienngoai\xayda\sky_xayda_old.png";
    static string OUT = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hud\giaodienngoai\xayda\sky_xayda.png";
    const int W = 510, H = 300;

    static Bitmap Nap(string path)
    {
        using (var fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var src = new Bitmap(fs))
        {
            var bmp = new Bitmap(src.Width, src.Height, PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(bmp)) { g.DrawImage(src, 0, 0); }
            return bmp;
        }
    }

    static void Luu(Bitmap bmp, string path)
    {
        string tmp = path + ".tmp.png";
        using (var clone = (Bitmap)bmp.Clone())
            clone.Save(tmp, ImageFormat.Png);
        File.Copy(tmp, path, true);
        File.Delete(tmp);
    }

    // Doc pixel thanh mang int ARGB (0..255 tung kenh, luu packed 0xAARRGGBB).
    static int[] DocPixel(Bitmap bmp)
    {
        var data = new int[bmp.Width * bmp.Height];
        var bd = bmp.LockBits(new Rectangle(0, 0, bmp.Width, bmp.Height), ImageLockMode.ReadOnly, PixelFormat.Format32bppArgb);
        try
        {
            int stride = bd.Stride;
            for (int y = 0; y < bmp.Height; y++)
            {
                unsafe
                {
                    byte* row = (byte*)bd.Scan0 + y * stride;
                    for (int x = 0; x < bmp.Width; x++)
                    {
                        int b = row[x * 4], g = row[x * 4 + 1], r = row[x * 4 + 2], a = row[x * 4 + 3];
                        data[y * bmp.Width + x] = (a << 24) | (r << 16) | (g << 8) | b;
                    }
                }
            }
        }
        finally { bmp.UnlockBits(bd); }
        return data;
    }

    static void GhiPixel(Bitmap bmp, int[] data)
    {
        var bd = bmp.LockBits(new Rectangle(0, 0, bmp.Width, bmp.Height), ImageLockMode.WriteOnly, PixelFormat.Format32bppArgb);
        try
        {
            int stride = bd.Stride;
            for (int y = 0; y < bmp.Height; y++)
            {
                unsafe
                {
                    byte* row = (byte*)bd.Scan0 + y * stride;
                    for (int x = 0; x < bmp.Width; x++)
                    {
                        int p = data[y * bmp.Width + x];
                        row[x * 4] = (byte)(p & 0xFF);
                        row[x * 4 + 1] = (byte)((p >> 8) & 0xFF);
                        row[x * 4 + 2] = (byte)((p >> 16) & 0xFF);
                        row[x * 4 + 3] = (byte)((p >> 24) & 0xFF);
                    }
                }
            }
        }
        finally { bmp.UnlockBits(bd); }
    }

    static void BoxBlur(int[] d, int w, int h, int passes)
    {
        for (int pass = 0; pass < passes; pass++)
        {
            var next = new int[d.Length];
            for (int y = 0; y < h; y++)
            for (int x = 0; x < w; x++)
            {
                long r = 0, g = 0, b = 0, a = 0;
                int n = 0;
                for (int dy = -1; dy <= 1; dy++)
                for (int dx = -1; dx <= 1; dx++)
                {
                    int nx = Math.Min(w - 1, Math.Max(0, x + dx));
                    int ny = Math.Min(h - 1, Math.Max(0, y + dy));
                    int p = d[ny * w + nx];
                    r += (p >> 16) & 0xFF; g += (p >> 8) & 0xFF; b += p & 0xFF; a += (p >> 24) & 0xFF; n++;
                }
                next[y * w + x] = ((int)(a / n) << 24) | ((int)(r / n) << 16) | ((int)(g / n) << 8) | (int)(b / n);
            }
            Array.Copy(next, d, d.Length);
        }
    }

    public static void Main()
    {
        if (!File.Exists(SRC))
        {
            // Lan dau chua co backup: copy tu file hien tai.
            File.Copy(OUT, SRC, true);
        }
        using (var src = Nap(SRC))
        {
            var outBmp = new Bitmap(W, H, PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(outBmp))
            {
                g.InterpolationMode = InterpolationMode.HighQualityBicubic;
                g.PixelOffsetMode = PixelOffsetMode.HighQuality;
                g.DrawImage(src, new Rectangle(0, 0, 255, 150), new Rectangle(0, 0, src.Width, src.Height), GraphicsUnit.Pixel);
                g.DrawImage(src, new Rectangle(255, 0, 255, 150), new Rectangle(src.Width, 0, -src.Width, src.Height), GraphicsUnit.Pixel);
                g.DrawImage(src, new Rectangle(0, 150, 255, 150), new Rectangle(0, src.Height, src.Width, -src.Height), GraphicsUnit.Pixel);
                g.DrawImage(src, new Rectangle(255, 150, 255, 150), new Rectangle(src.Width, src.Height, -src.Width, -src.Height), GraphicsUnit.Pixel);
            }

            int[] px = DocPixel(outBmp);
            BoxBlur(px, W, H, 6);
            // Gradient do: tren sang nhe, duoi am vang nhe.
            for (int y = 0; y < H; y++)
            for (int x = 0; x < W; x++)
            {
                int p = px[y * W + x];
                int r = (p >> 16) & 0xFF, gg = (p >> 8) & 0xFF, b = p & 0xFF;
                float t = (float)y / (H - 1); // 0 tren, 1 duoi
                if (t < 0.35f)
                {
                    float k = (float)(0.35f - t) / 0.35f * 22f;
                    r = Math.Min(255, r + (int)k); gg = Math.Min(255, gg + (int)(k * 0.9f)); b = Math.Min(255, b + (int)(k * 0.6f));
                }
                else if (t > 0.7f)
                {
                    float k = (t - 0.7f) / 0.3f * 12f;
                    r = Math.Max(0, r - (int)(k * 0.4f)); gg = Math.Max(0, gg - (int)(k * 0.7f)); b = Math.Max(0, b - (int)(k * 0.9f));
                }
                px[y * W + x] = (255 << 24) | (r << 16) | (gg << 8) | b;
            }
            GhiPixel(outBmp, px);

            // May mem: ellipses nhe, ve ca ban sao offset +-W/+-H de khit mep.
            using (var g = Graphics.FromImage(outBmp))
            {
                g.SmoothingMode = SmoothingMode.HighQuality;
                using (var brush = new SolidBrush(Color.FromArgb(34, 255, 252, 235)))
                {
                    int[,] clouds = new int[,] { { 90, 60, 95, 22 }, { 240, 40, 110, 20 }, { 400, 80, 100, 22 }, { 160, 180, 105, 20 }, { 350, 210, 95, 20 } };
                    for (int c = 0; c < clouds.GetLength(0); c++)
                    {
                        for (int dx = -1; dx <= 1; dx++)
                        for (int dy = -1; dy <= 1; dy++)
                        {
                            g.FillEllipse(brush, clouds[c, 0] + dx * W - clouds[c, 2] / 2, clouds[c, 1] + dy * H - clouds[c, 3] / 2, clouds[c, 2], clouds[c, 3]);
                        }
                    }
                }
            }

            Luu(outBmp, OUT);
            outBmp.Dispose();
        }
        Console.WriteLine("OK sky_xayda 510x300 blur+gradient+may -> " + OUT);
    }
}
