using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.IO;
using System.Runtime.InteropServices;

// Lam min 4 mep texture nen de khong con vien o khi lap:
// - Mep ngang (trai/phai): mo rong 4 pixel ben trong, tron alpha+mau theo
//   gradient de pixel bien dung alpha 255 va mau lien tuc voi noi.
// - Mep tren: tron alpha, mau lerp ve mau truong (sky) o 4 pixel dau.
// - Hang cuoi da alpha 255 (do truoc: 0/108), chi xu ly trai/phai/tre.
public static class LamMinMeo
{
    static string Root = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hud\giaodienngoai\";

    static void Lam(string rel, Color topFill)
    {
        string path = Root + rel.Replace('/', '\\');
        Bitmap bmp;
        using (var fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var src = new Bitmap(fs))
        {
            bmp = new Bitmap(src.Width, src.Height, PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(bmp)) g.DrawImage(src, 0, 0);
        }
        int W = bmp.Width, H = bmp.Height;
        BitmapData d = bmp.LockBits(new Rectangle(0, 0, W, H), ImageLockMode.ReadWrite, PixelFormat.Format32bppArgb);
        try
        {
            int Stride = d.Stride;
            // Doc mau goc vao mang [y, x] de tinh lien tuc
            int[,,] px = new int[H, W, 4];
            for (int y = 0; y < H; y++)
                for (int x = 0; x < W; x++)
                {
                    int o = y * Stride + x * 4;
                    px[y, x, 0] = Marshal.ReadByte(d.Scan0, o);
                    px[y, x, 1] = Marshal.ReadByte(d.Scan0, o + 1);
                    px[y, x, 2] = Marshal.ReadByte(d.Scan0, o + 2);
                    px[y, x, 3] = Marshal.ReadByte(d.Scan0, o + 3);
                }

            int B = 4; // do rong ban lam min (pixel)
            // 1) Mep trai/phai: lap mot cheo mau vao 4 pixel bien, alpha -> 255
            for (int y = 0; y < H; y++)
            {
                // Trai: pixel x=B la diem neo (da alpha 255 o day? neu khong, lay x=B+1..)
                for (int x = 0; x < B; x++)
                {
                    // Neo: pixel gan nhat o x=B..B+4 co alpha cao nhat
                    int best = B;
                    for (int k = B; k <= Math.Min(W - 1, B + 4); k++)
                        if (px[y, k, 3] > px[y, best, 3]) best = k;
                    float t = x / (float)best; // 0 = bien, 1 = neo
                    for (int c = 0; c < 3; c++)
                        px[y, x, c] = (int)Math.Round(px[y, best, c] * t + px[y, x, c] * (1f - t));
                    px[y, x, 3] = (int)Math.Round(255f * t + px[y, x, 3] * (1f - t));
                }
                for (int x = W - 1; x >= W - B; x--)
                {
                    int best = W - 1 - B;
                    for (int k = W - 1 - B; k >= Math.Max(0, W - 1 - B - 4); k--)
                        if (px[y, k, 3] > px[y, best, 3]) best = k;
                    float t = (W - 1 - x) / (float)(W - 1 - best);
                    for (int c = 0; c < 3; c++)
                        px[y, x, c] = (int)Math.Round(px[y, best, c] * t + px[y, x, c] * (1f - t));
                    px[y, x, 3] = (int)Math.Round(255f * t + px[y, x, 3] * (1f - t));
                }
            }
            // 2) Mep tren: lerp mau ve topFill, alpha -> 255 trong B pixel dau
            for (int y = 0; y < B; y++)
            {
                float t = y / (float)B;
                for (int x = 0; x < W; x++)
                {
                    px[y, x, 0] = (int)Math.Round(topFill.B * (1f - t) + px[y, x, 0] * t);
                    px[y, x, 1] = (int)Math.Round(topFill.G * (1f - t) + px[y, x, 1] * t);
                    px[y, x, 2] = (int)Math.Round(topFill.R * (1f - t) + px[y, x, 2] * t);
                    px[y, x, 3] = (int)Math.Round(255f * (1f - t) + px[y, x, 3] * t);
                }
            }
            // Ghi lai
            for (int y = 0; y < H; y++)
                for (int x = 0; x < W; x++)
                {
                    int o = y * Stride + x * 4;
                    Marshal.WriteByte(d.Scan0, o, (byte)px[y, x, 0]);
                    Marshal.WriteByte(d.Scan0, o + 1, (byte)px[y, x, 1]);
                    Marshal.WriteByte(d.Scan0, o + 2, (byte)px[y, x, 2]);
                    Marshal.WriteByte(d.Scan0, o + 3, (byte)px[y, x, 3]);
                }
        }
        finally { bmp.UnlockBits(d); }

        string tmp = path + ".tmp.png";
        bmp.Save(tmp, ImageFormat.Png);
        bmp.Dispose();
        File.Delete(path);
        File.Move(tmp, path);
        Console.WriteLine("OK " + rel);
    }

    public static void Main()
    {
        // Mau mau truong tren cua tung hang (lay theo mau sky cua hang phia tren).
        Color skyNamek = Color.FromArgb(57, 222, 170);
        Color skyTraidat = Color.FromArgb(57, 171, 245);
        Color skyXayda = Color.FromArgb(232, 196, 94);

        string[] planets = new string[] { "namek", "traidat", "xayda" };
        Color[] tops = new Color[] { skyNamek, skyTraidat, skyXayda };
        foreach (string planet in planets)
        {
            Color top = Array.IndexOf(planets, planet) == 0 ? skyNamek
                : (Array.IndexOf(planets, planet) == 1 ? skyTraidat : skyXayda);
            Lam(planet + "/nuixa_" + planet + ".png", top);
            Lam(planet + "/nui_" + planet + ".png", top);
            Lam(planet + "/nuicay_" + planet + ".png", top);
            Lam(planet + "/nuithap_" + planet + ".png", top);
        }
        Console.WriteLine("Done.");
    }
}
