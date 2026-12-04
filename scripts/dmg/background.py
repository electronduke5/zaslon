"""Draws the Zaslon disk image background: scripts/dmg/background.png and background@2x.png.

Needs Pillow. The images are committed, so a build doesn't run this; run it again after changing the look:
    python3 scripts/dmg/background.py && tiffutil -cathidpicheck scripts/dmg/background.png scripts/dmg/background@2x.png -out scripts/dmg/background.tiff
Icon positions here must match scripts/dmg/settings.py (APP_AT, APPS_AT).
"""
import os
from PIL import Image, ImageDraw, ImageFilter, ImageFont

W, H = 600, 380
APP_AT, APPS_AT = (160, 175), (440, 175)  # icon centres, in points
INK = (14, 17, 20)          # --night
SIGNAL = (56, 178, 240)     # --signal
SNOW = (238, 242, 245)
HERE = os.path.dirname(os.path.abspath(__file__))
FONT = "/System/Library/Fonts/HelveticaNeue.ttc"


def draw(scale):
    s = lambda v: int(round(v * scale))
    img = Image.new("RGB", (s(W), s(H)), INK)

    # soft blue glow behind the arrow
    glow = Image.new("L", img.size, 0)
    ImageDraw.Draw(glow).ellipse([s(170), s(60), s(430), s(290)], fill=70)
    glow = glow.filter(ImageFilter.GaussianBlur(s(60)))
    img.paste(Image.new("RGB", img.size, (24, 70, 98)), (0, 0), glow)

    d = ImageDraw.Draw(img)
    # faint dot grid, like the site's demo stage
    for y in range(s(14), s(H), s(22)):
        for x in range(s(14), s(W), s(22)):
            d.ellipse([x - s(.8), y - s(.8), x + s(.8), y + s(.8)], fill=(30, 36, 42))

    # dashed arrow from the app to Applications
    y = s(APP_AT[1])
    x0, x1 = s(APP_AT[0] + 78), s(APPS_AT[0] - 84)
    dash, gap = s(10), s(7)
    x = x0
    while x < x1 - s(14):
        d.rounded_rectangle([x, y - s(2), min(x + dash, x1 - s(14)), y + s(2)], radius=s(2), fill=SIGNAL)
        x += dash + gap
    d.polygon([(x1, y), (x1 - s(16), y - s(10)), (x1 - s(16), y + s(10))], fill=SIGNAL)

    # striped barrier along the bottom edge
    band_y = s(H - 10)
    stripe = Image.new("RGB", (s(W), s(10)), SIGNAL)
    sd = ImageDraw.Draw(stripe)
    for i in range(-2, W // 14 + 3):
        bx = s(i * 28)
        sd.polygon([(bx, s(10)), (bx + s(10), 0), (bx + s(24), 0), (bx + s(14), s(10))], fill=SNOW)
    img.paste(stripe, (0, band_y))

    title = ImageFont.truetype(FONT, s(15), index=1)  # Medium
    text = "Перетащите Заслон в «Программы»"
    tw = d.textlength(text, font=title)
    d.text(((s(W) - tw) / 2, s(296)), text, font=title, fill=(150, 160, 170))
    return img


draw(1).save(os.path.join(HERE, "background.png"))
draw(2).save(os.path.join(HERE, "background@2x.png"))
print("drew", os.path.join(HERE, "background.png"), "and @2x")
