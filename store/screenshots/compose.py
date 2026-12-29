#!/usr/bin/env python3
"""把实拍截图排成 App Store 截图。需要 Python 3 和 Pillow：pip install pillow
用法：python3 compose.py zh   （或 en）
读 shots.json 和 raw/，写到 final/<语言>/。尺寸准确，没有透明底。
有 raw/<语言>/ 时优先用里面的截图。"""
import functools, json, os, sys
from PIL import Image, ImageDraw, ImageFilter, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
lang = sys.argv[1] if len(sys.argv) > 1 else "zh"
cfg = json.load(open(os.path.join(HERE, "shots.json"), encoding="utf-8"))
# 数值单位都是最终图的像素。
LAYOUT = {
    "iphone": dict(font=136, lead=170, text_y=170, one_line=False, screen_w=940, y=640, bezel=24, radius=128, margin=90),
    "ipad":   dict(font=124, lead=160, text_y=130, one_line=True, screen_w=2040, y=380, bezel=36, radius=44, margin=160),
}

@functools.lru_cache(None)
def font(size):
    f = ImageFont.truetype(os.path.join(HERE, "fonts", "NotoSansSC.ttf"), size)
    f.set_variation_by_axes([800])
    return f

def rounded(size, radius):
    big = Image.new("L", (size[0] * 4, size[1] * 4), 0)
    ImageDraw.Draw(big).rounded_rectangle((0, 0, big.width - 1, big.height - 1), radius * 4, fill=255)
    return big.resize(size, Image.LANCZOS)

def make(shot):
    W, H = cfg["sizes"][shot["device"]]
    L = LAYOUT[shot["device"]]
    im = Image.new("RGB", (W, H), shot["bg"])
    d = ImageDraw.Draw(im)
    rows = shot[lang]
    if L["one_line"]:
        rows = [("" if lang == "zh" else " ").join(rows)]
    size = L["font"]
    while max(d.textlength(r, font=font(size)) for r in rows) > W - 2 * L["margin"]:
        size -= 2
    if size < L["font"] * 0.8:
        raise SystemExit(f"{shot['raw']}：标题太长，请缩短：{rows}")
    f = font(size)
    for i, r in enumerate(rows):
        # 行尾的全角标点不算进宽度，字才会看着居中
        x = (W - d.textlength(r.rstrip("，。？！、"), font=f)) / 2
        d.text((x, L["text_y"] + i * L["lead"] + L["lead"] / 2), r, font=f, fill=cfg["ink"], anchor="lm")
    path = os.path.join(HERE, "raw", lang, shot["raw"] + ".png")
    if not os.path.exists(path):
        path = os.path.join(HERE, "raw", shot["raw"] + ".png")
    raw = Image.open(path).convert("RGB")
    if abs(raw.width / raw.height - W / H) > 0.01:
        raise SystemExit(f"{path}：比例不对，应为 {W}×{H}，现在是 {raw.width}×{raw.height}")
    sw = L["screen_w"]; sh = round(sw * raw.height / raw.width); b = L["bezel"]
    x = (W - sw) // 2; y = L["y"]
    outer = (sw + 2 * b, sh + 2 * b)
    shadow = Image.new("L", (W, H), 0)
    shadow.paste(rounded(outer, L["radius"] + b).point(lambda v: v * 0.30), (x - b, y - b + 24))
    im.paste("#000000", (0, 0), shadow.filter(ImageFilter.GaussianBlur(36)))
    im.paste("#0b0b0d", (x - b, y - b), rounded(outer, L["radius"] + b))
    inner = (outer[0] - 8, outer[1] - 8)
    im.paste("#3a3a40", (x - b + 4, y - b + 4), rounded(inner, L["radius"] + b - 4))
    inner = (outer[0] - 14, outer[1] - 14)
    im.paste("#0b0b0d", (x - b + 7, y - b + 7), rounded(inner, L["radius"] + b - 7))
    im.paste(raw.resize((sw, sh), Image.LANCZOS), (x, y), rounded((sw, sh), L["radius"]))
    if shot["device"] == "iphone":  # 模拟器截图里没有灵动岛，这里补上
        k = sw / 440
        iw, ih = round(125 * k), round(37 * k)
        im.paste("#000000", ((W - iw) // 2, y + round(14 * k)), rounded((iw, ih), ih // 2))
    out = os.path.join(HERE, "final", lang)
    os.makedirs(out, exist_ok=True)
    im.save(os.path.join(out, shot["raw"] + ".png"))

for s in cfg["shots"]:
    make(s)
    print("final/%s/%s.png" % (lang, s["raw"]))
