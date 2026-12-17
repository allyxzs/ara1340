#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: black-and-gold cinema marquee with chasing bulbs,
poster wall (cartazera) and gold KPI cards.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
GOLD = (201, 162, 39)
BRIGHT = (255, 215, 94)
CREAM = (243, 233, 207)
MUTED = (203, 189, 143)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def bulbs(d, y, phase, x0=70, x1=1130, n=27):
    for i in range(n):
        x = x0 + (x1 - x0) * i / (n - 1)
        lit = (i + phase) % 2 == 0
        if lit:
            d.ellipse([x - 13, y - 13, x + 13, y + 13], fill=BRIGHT + (70,))
            d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=BRIGHT)
        else:
            d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=(92, 71, 18))


POSTERS = [("1902", "A Trip to", "the Moon"), ("1922", "Nosferatu", "Murnau"),
           ("1936", "Modern", "Times"), ("1942", "Casablanca", "Curtiz"),
           ("1948", "Bicycle", "Thieves"), ("1966", "Persona", "Bergman")]


def frame(phase=0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 6, 5))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7 + y // 60, 6 + y // 80, 5))
    d.ellipse([300, -320, 900, 180], fill=(255, 190, 40, 36))
    # top pills
    d.rounded_rectangle([48, 30, 470, 84], 27, fill=(255, 215, 94, 18), outline=GOLD + (140,))
    d.text((72, 44), "ARA 1340 · Classic Cinema", font=font(24, True), fill=CREAM)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 30, x + 60, 84], 27, fill=BRIGHT if i == 0 else (255, 215, 94, 22))
        d.text((x + 15, 46), lab, font=font(19, True), fill=(36, 26, 2) if i == 0 else CREAM)
    # marquee hero
    d.rounded_rectangle([48, 108, 1152, 348], 30, fill=(18, 13, 3), outline=GOLD, width=4)
    bulbs(d, 140, phase)
    d.text((600, 168), "N O W   S H O W I N G", font=font(20, True), fill=GOLD, anchor="ma")
    d.text((600, 198), "CLASSIC CINEMA CURATOR", font=font(46, True), fill=BRIGHT, anchor="ma")
    d.text((600, 262), "480 min program · 5 decades · 6 genres · 5 countries",
           font=font(24), fill=MUTED, anchor="ma")
    bulbs(d, 316, phase + 1)
    # poster wall
    for i, (yr, t1, t2) in enumerate(POSTERS):
        x = 48 + i * 186
        hl = i == phase % len(POSTERS)
        d.rounded_rectangle([x, 386, x + 168, 620], 14, fill=(30, 22, 6),
                            outline=BRIGHT if hl else GOLD, width=4 if hl else 2)
        d.text((x + 18, 404), yr, font=font(36, True), fill=BRIGHT)
        d.text((x + 18, 458), t1, font=font(21, True), fill=(255, 243, 214))
        d.text((x + 18, 486), t2, font=font(21, True), fill=(255, 243, 214))
        d.rounded_rectangle([x + 16, 556, x + 120, 590], 17, outline=GOLD + (200,))
        d.text((x + 28, 563), "imp 9.x/10", font=font(16), fill=BRIGHT)
    # footer KPI strip
    d.text((52, 656), "GAPS: 1910s · animation, documentary, noir", font=font(22, True), fill=MUTED)
    d.text((52, 692), "RESTORATION: Nosferatu (critical) first", font=font(22, True), fill=(255, 181, 154))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=160, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
