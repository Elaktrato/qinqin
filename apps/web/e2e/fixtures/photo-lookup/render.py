"""Renders the photo-lookup e2e fixtures: a Chinese and a Japanese sign, as a phone would photograph them
(a sign on a wall, some margin, slight blur, JPEG). Usage: python3 render_signs.py <fonts dir> <out dir>"""
import sys, random
from PIL import Image, ImageDraw, ImageFont, ImageFilter

fonts, out = sys.argv[1], sys.argv[2]

def sign(path, font_file, lines, size, panel, ink, vertical=False, seed=1):
    rnd = random.Random(seed)
    W, H = 900, 1200
    img = Image.new('RGB', (W, H), (176, 170, 160))
    d = ImageDraw.Draw(img)
    # a faint wall texture
    for _ in range(4000):
        x, y = rnd.randrange(W), rnd.randrange(H)
        g = rnd.randrange(150, 195)
        d.point((x, y), fill=(g, g - 4, g - 10))
    font = ImageFont.truetype(font_file, size)
    font.set_variation_by_axes([600])
    if vertical:
        cols = lines
        colw = int(size * 1.5)
        rows = max(len(c) for c in cols)
        pw, ph = colw * len(cols) + size, int(rows * size * 1.15) + size
    else:
        boxes = [d.textbbox((0, 0), l, font=font) for l in lines]
        pw = max(b[2] - b[0] for b in boxes) + size * 2
        ph = int(len(lines) * size * 1.5) + size
    x0, y0 = (W - pw) // 2, (H - ph) // 2
    d.rounded_rectangle((x0, y0, x0 + pw, y0 + ph), radius=24, fill=panel)
    if vertical:
        for i, col in enumerate(cols):  # right to left
            cx = x0 + pw - size // 2 - colw * (i + 1) + (colw - size) // 2
            for j, ch in enumerate(col):
                d.text((cx, y0 + size // 2 + int(j * size * 1.15)), ch, font=font, fill=ink)
    else:
        for i, l in enumerate(lines):
            b = d.textbbox((0, 0), l, font=font)
            d.text((x0 + (pw - (b[2] - b[0])) // 2 - b[0], y0 + size // 2 + int(i * size * 1.5)), l, font=font, fill=ink)
    img = img.filter(ImageFilter.GaussianBlur(0.8))
    img.save(path, 'JPEG', quality=85, optimize=True)

sign(f'{out}/zh-sign.jpg', f'{fonts}/NotoSansSC.ttf', ['禁止吸烟', '出口'], 120, (24, 96, 64), (250, 250, 245), seed=1)
sign(f'{out}/ja-sign.jpg', f'{fonts}/NotoSansJP.ttf', ['東京駅', '出口はこちら'], 104, (245, 245, 238), (30, 40, 90), seed=2)
sign(f'{out}/ja-vertical-sign.jpg', f'{fonts}/NotoSansJP.ttf', ['定休日', '月曜日'], 104, (245, 240, 225), (20, 20, 20), vertical=True, seed=3)
