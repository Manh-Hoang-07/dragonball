using System;
using System.Drawing;

static class CotDat
{
    static void Cot(string p, int x)
    {
        using (var b = new Bitmap(p))
        {
            int first = -1, last = -1, opaque = 0;
            for (int j = 0; j < b.Height; j++)
            {
                if (b.GetPixel(x, j).A > 10) { if (first < 0) first = j; last = j; opaque++; }
            }
            Console.WriteLine(p + " x=" + x + " first=" + first + " last=" + last + " opaqueRows=" + opaque + "/" + b.Height);
            // do dac cua phan duoi: rows 1600..2015
            int lo = 0, hi = 0;
            for (int j = 1600; j < b.Height; j++) { hi++; if (b.GetPixel(x, j).A > 10) lo++; }
            Console.WriteLine("   rows 1600..2015 opaque " + lo + "/" + hi);
            // runs trong 1300..2015
            bool inRun = false; int start = 0;
            for (int j = 1300; j < b.Height; j++)
            {
                bool op = b.GetPixel(x, j).A > 10;
                if (op && !inRun) { start = j; inRun = true; }
                if (!op && inRun) { Console.WriteLine("   run " + start + ".." + (j - 1)); inRun = false; }
            }
            if (inRun) Console.WriteLine("   run " + start + ".." + (b.Height - 1));
        }
    }

    static void Main()
    {
        string a = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets";
        Cot(a + @"\map\traidat\lang_aru\maparu.png", 1300);
        Cot(a + @"\map\traidat\lang_aru\maparu.png", 100);
        Cot(a + @"\map\traidat\lang_aru\maparusau.png", 1300);
        Cot(a + @"\map\traidat\lang_aru\maparusau.png", 100);
        Cot(a + @"\map\traidat\doi_hoacuc_moi\mapdoi_hoacuc_moi.png", 1300);
    }
}
