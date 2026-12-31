using System;
using System.Drawing;

static class DoSauDat
{
    static void Measure(string p)
    {
        using (var b = new Bitmap(p))
        {
            int first = -1, last = -1;
            for (int j = 0; j < b.Height; j++)
            {
                bool any = false;
                for (int i = 0; i < b.Width; i += 24)
                {
                    if (b.GetPixel(i, j).A > 10) { any = true; break; }
                }
                if (any && first < 0) first = j;
                if (any) last = j;
            }
            Console.WriteLine(p + " " + b.Width + "x" + b.Height + " first=" + first + " last=" + last + " depth=" + (last - first));
        }
    }

    static void Main()
    {
        string a = @"D:\Source\Dragonball\frontend\ngoc-rong-online\assets";
        Measure(a + @"\map\traidat\lang_aru\maparu.png");
        Measure(a + @"\map\traidat\lang_aru\maparusau.png");
        Measure(a + @"\map\traidat\doi_hoacuc_moi\mapdoi_hoacuc_moi.png");
        Measure(a + @"\map\traidat\doi_hoacuc_moi\mapdoi_hoacuc_moisau.png");
        Measure(a + @"\map\xayda\sa_mac_xayda\mapsa_mac_xayda.png");
    }
}
