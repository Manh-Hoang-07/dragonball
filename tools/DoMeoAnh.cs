using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.IO;
using System.Runtime.InteropServices;

public static class DoMeoAnh
{
    static void Do(string path)
    {
        using (var fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read))
        using (var src = new Bitmap(fs))
        {
            var bmp = new Bitmap(src.Width, src.Height, PixelFormat.Format32bppArgb);
            using (var g = Graphics.FromImage(bmp)) g.DrawImage(src, 0, 0);
            int W = bmp.Width, H = bmp.Height;
            BitmapData d = bmp.LockBits(new Rectangle(0, 0, W, H), ImageLockMode.ReadOnly, PixelFormat.Format32bppArgb);
            try
            {
                // Moi pixel BGRA (4 byte). Do alpha cua cot trai/phai va hang tren/duoi.
                int colL = 0, colR = 0, rowT = 0, rowB = 0;
                for (int y = 0; y < H; y++)
                {
                    int aL = Marshal.ReadByte(d.Scan0, y * d.Stride + 3);
                    int aR = Marshal.ReadByte(d.Scan0, y * d.Stride + (W - 1) * 4 + 3);
                    if (aL < 255) colL++;
                    if (aR < 255) colR++;
                }
                for (int x = 0; x < W; x++)
                {
                    int aT = Marshal.ReadByte(d.Scan0, x * 4 + 3);
                    int aB = Marshal.ReadByte(d.Scan0, (H - 1) * d.Stride + x * 4 + 3);
                    if (aT < 255) rowT++;
                    if (aB < 255) rowB++;
                }
                Console.WriteLine(Path.GetFileName(path) + " " + W + "x" + H
                    + " cotTrai<255: " + colL + "/" + H
                    + " cotPhai<255: " + colR + "/" + H
                    + " hangTren<255: " + rowT + "/" + W
                    + " hangDuoi<255: " + rowB + "/" + W);
            }
            finally { bmp.UnlockBits(d); }
            // Mau goc trai / goc phai (pixel dau tien co alpha>0)
            Color cL = bmp.GetPixel(0, H / 2), cR = bmp.GetPixel(W - 1, H / 2);
            Console.WriteLine("   mid trai: A" + cL.A + " R" + cL.R + " G" + cL.G + " B" + cL.B
                + " | mid phai: A" + cR.A + " R" + cR.R + " G" + cR.G + " B" + cR.B);
        }
    }

    public static void Main(string[] args)
    {
        string baseDir = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets\hud\giaodienngoai\namek";
        foreach (string f in new string[] { "sky_namek.png", "nuixa_namek.png", "nui_namek.png", "nuicay_namek.png", "nuithap_namek.png" })
            Do(Path.Combine(baseDir, f));
    }
}
