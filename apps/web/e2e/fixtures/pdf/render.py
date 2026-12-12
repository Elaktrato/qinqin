"""Renders the PDF fixtures of the Reader's PDF import (#469). Usage: python3 render.py <fonts dir> <out dir>

- zh-text.pdf: two pages of Chinese with a text layer, Noto Sans SC embedded (a subset), page 2 with two paragraphs
  wrapped over several lines.
- ja-vertical.pdf: two pages of Japanese set vertically with the Adobe-Japan1 font HeiseiMin-W3 through the
  predefined CMap UniJIS-UCS2-V, not embedded (as many Japanese PDFs are): its text needs pdf.js's CMap files.
- zh-scanned.pdf: two pages that are only pictures (JPEG) of Chinese text drawn with Noto Sans SC, no text layer,
  as a scanner makes them.

Needs reportlab and Pillow. The texts are the project's own; the fonts are the Noto files that
scripts/prepare-font-pack.mjs pins (SIL Open Font License 1.1)."""
import io
import sys

from PIL import Image, ImageDraw, ImageFilter, ImageFont
from reportlab.lib.pagesizes import A5
from reportlab.lib.utils import ImageReader
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.cidfonts import UnicodeCIDFont
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.pdfgen import canvas

fonts, out = sys.argv[1], sys.argv[2]
W, H = A5


def fixed(c):
    """No creation date or random id: the same input gives the same bytes."""
    c.setAuthor('qinqin contributors')
    c._doc.invariant = 1


def zh_text():
    pdfmetrics.registerFont(TTFont('NotoSansSC', f'{fonts}/NotoSansSC.ttf'))
    c = canvas.Canvas(f'{out}/zh-text.pdf', pagesize=A5, invariant=1)
    fixed(c)
    c.setTitle('中文课本')
    c.setFont('NotoSansSC', 20)
    c.drawString(48, H - 72, '第一课 你好')
    c.setFont('NotoSansSC', 14)
    c.drawString(48, H - 112, '你好！我在中国学习。')
    c.drawString(48, H - 136, '我喝茶。')
    c.showPage()
    # A paragraph wrapped over three lines, then a short last line; a second paragraph starts indented.
    c.setFont('NotoSansSC', 14)
    lines = ['我每天学习中文，早上喝', '茶，晚上看书。我在中国', '学习了三年。', '　　你好，我们一起学习吧。']
    for i, line in enumerate(lines):
        c.drawString(48, H - 72 - i * 24, line)
    c.showPage()
    c.save()


def ja_vertical():
    pdfmetrics.registerFont(UnicodeCIDFont('HeiseiMin-W3', isVertical=True))
    c = canvas.Canvas(f'{out}/ja-vertical.pdf', pagesize=A5, invariant=1)
    fixed(c)
    c.setTitle('日本語の本')
    # The second column of page 1 starts a paragraph: one character lower (字下げ).
    pages = [['私は学校に行きます。', '水を飲みます。'], ['学生は本を読みます。']]
    for columns in pages:
        c.setFont('HeiseiMin-W3', 16)
        for i, col in enumerate(columns):  # right to left
            c.drawString(W - 64 - i * 32, H - 64 - (16 if i else 0), col)
        c.showPage()
    c.save()


def scanned_page(lines, seed):
    """A page as a scanner sees it: black text on off-white, a little blur, JPEG."""
    scale = 4  # about 290 dpi on A5
    img = Image.new('L', (int(W * scale / 1.0 * 1), int(H * scale)), 246)
    d = ImageDraw.Draw(img)
    font = ImageFont.truetype(f'{fonts}/NotoSansSC.ttf', 18 * scale)
    font.set_variation_by_axes([500])
    for i, line in enumerate(lines):
        d.text((48 * scale, (64 + i * 32) * scale), line, font=font, fill=20)
    img = img.filter(ImageFilter.GaussianBlur(0.6))
    buf = io.BytesIO()
    img.save(buf, 'JPEG', quality=80, optimize=True)
    buf.seek(0)
    return ImageReader(buf)


def zh_scanned():
    c = canvas.Canvas(f'{out}/zh-scanned.pdf', pagesize=A5, invariant=1)
    fixed(c)
    for i, lines in enumerate([['你好！', '我在中国学习。'], ['我每天早上喝茶。', '我在中国学习中文。']]):
        c.drawImage(scanned_page(lines, i), 0, 0, width=W, height=H)
        c.showPage()
    c.save()


zh_text()
ja_vertical()
zh_scanned()
