"""把 final/ 里的图拼成总览，方便一眼看完。先运行 compose.py。"""
import glob
from PIL import Image
for dev, h in (("iphone", 1100), ("ipad", 620)):
    rows = []
    for lang in ("zh", "en"):
        ims = [Image.open(f) for f in sorted(glob.glob(f"final/{lang}/{dev}*"))]
        rows.append([i.resize((round(i.width * h / i.height), h), Image.LANCZOS) for i in ims])
    g = 24
    out = Image.new("RGB", (sum(i.width for i in rows[0]) + g * (len(rows[0]) + 1), 2 * h + 3 * g), "#e6e6ea")
    for r, ims in enumerate(rows):
        x = g
        for i in ims:
            out.paste(i, (x, g + r * (h + g)))
            x += i.width + g
    out.save(f"overview-{dev}.png")
