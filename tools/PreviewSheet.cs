using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;

public static class PreviewSheet
{
    static void Main()
    {
        var files = new[] {
            @"D:\Source\Dragonball\_maptest\preview_1001_trai.png",
            @"D:\Source\Dragonball\_maptest\preview_1001_phai.png",
            @"D:\Source\Dragonball\_maptest\preview_1009_trai.png",
            @"D:\Source\Dragonball\_maptest\preview_1009_phai.png",
            @"D:\Source\Dragonball\_maptest\preview_1005_trai.png",
            @"D:\Source\Dragonball\_maptest\preview_1005_phai.png"
        };
        var labels = new[] {
            "1001 Doi Hoa Cuc Moi - trai", "1001 Doi Hoa Cuc Moi - phai",
            "1009 Sa Mac Xayda - trai", "1009 Sa Mac Xayda - phai",
            "1005 Bang Namek - trai", "1005 Bang Namek - phai"
        };
        const int cellW = 1020, cellH = 610, labelH = 26;
        using (var sheet = new Bitmap(cellW * 2, (cellH + labelH) * 3, System.Drawing.Imaging.PixelFormat.Format32bppArgb))
        using (var g = Graphics.FromImage(sheet))
        {
            g.InterpolationMode = InterpolationMode.HighQualityBicubic;
            g.Clear(Color.FromArgb(32, 32, 32));
            using (var font = new Font("Segoe UI", 13, FontStyle.Bold))
            using (var brush = new SolidBrush(Color.White))
            {
                for (int i = 0; i < files.Length; i++)
                {
                    int col = i % 2, row = i / 2;
                    int x = col * cellW, y = row * (cellH + labelH);
                    using (var bmp = new Bitmap(files[i]))
                        g.DrawImage(bmp, new Rectangle(x, y + labelH, cellW, cellH));
                    g.DrawString(labels[i], font, brush, x + 6, y + 5);
                }
            }
            sheet.Save(@"D:\Source\Dragonball\_maptest\preview_3map.png");
        }
        Console.WriteLine("OK preview_3map.png");
    }
}
