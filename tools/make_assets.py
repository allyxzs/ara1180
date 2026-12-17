#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
NUM = "1180"; TITLE = "Grief Companion"; HERO = "arcs"
ACCENT = "#e7c98a"; ACCENT2 = "#b98a3e"; BG = "#171208"; INK = "#fbf3e2"
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), hx(BG)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        k = y / H
        d.line([(0, y), (W, y)], fill=tuple(int(hx(BG)[i] * (1 - k) + hx(ACCENT2)[i] * 0.35 * k) for i in range(3)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (50,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2) + (45,))
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA " + NUM + " \u00b7 " + TITLE, font=font(26, True), fill=hx(INK))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(20, 10, 16) if i == 0 else hx(INK))
    d.rounded_rectangle([48, 140, 700, 690], 32, fill=(255, 255, 255, 16), outline=(255, 255, 255, 50), width=2)
    if HERO == "iso":
        for i in range(12):
            cx = 150 + (i % 4) * 130 + (65 if (i // 4) % 2 else 0); cy = 230 + (i // 4) * 130 + int(6 * math.sin(t * 6 + i))
            d.polygon([(cx, cy - 38), (cx + 58, cy - 8), (cx, cy + 22), (cx - 58, cy - 8)], fill=hx(ACCENT) + (120 + 30 * (i % 4),))
            d.polygon([(cx - 58, cy - 8), (cx, cy + 22), (cx, cy + 72), (cx - 58, cy + 42)], fill=hx(ACCENT2) + (170,))
            d.polygon([(cx + 58, cy - 8), (cx, cy + 22), (cx, cy + 72), (cx + 58, cy + 42)], fill=hx(ACCENT2) + (90,))
    elif HERO == "arcs":
        for i, r in enumerate([70, 125, 180, 235, 290]):
            d.arc([375 - r, 640 - r, 375 + r, 640 + r], 180, 360, fill=hx(ACCENT) + (90 + 35 * i,), width=16)
        a = math.pi * (1.15 + 0.25 * t)
        d.ellipse([375 + 235 * math.cos(a) - 16, 640 + 235 * math.sin(a) - 16, 375 + 235 * math.cos(a) + 16, 640 + 235 * math.sin(a) + 16], fill=hx(ACCENT))
        d.ellipse([358, 623, 392, 657], fill=hx(ACCENT))
    elif HERO == "birds":
        for i, (x, y, s) in enumerate([(120, 300, 1.2), (330, 230, 0.95), (520, 330, 1.35), (200, 450, 0.85), (450, 500, 1.05), (580, 210, 0.7)]):
            yy = y + int(10 * math.sin(t * 6 + i * 1.3)); w = int(70 * s); h = int(30 * s)
            d.arc([x - w, yy - h, x, yy + h], 200, 340, fill=hx(ACCENT), width=8)
            d.arc([x, yy - h, x + w, yy + h], 200, 340, fill=hx(ACCENT), width=8)
            d.ellipse([x - 6, yy - 2, x + 6, yy + 10], fill=hx(ACCENT2))
        pts = [(70 + i * 6, 640 + 14 * math.sin(i / 8 + t * 6)) for i in range(95)]
        d.line(pts, fill=hx(ACCENT2), width=5)
    else:  # curtain
        for i in range(9):
            x = 84 + i * 66; lift = int(26 * abs(math.sin(t * 3 + i * 0.7))) if i % 2 else 0
            d.rounded_rectangle([x, 180, x + 52, 660 - lift], 26, fill=(hx(ACCENT) if i % 2 else hx(ACCENT2)) + (225 if i % 2 else 150,))
    # KPI cards right
    labels = ["Check-ins", "Mean mood (1–5)", "Mean sleep (h)", "Day streak"]; vals = ["7", "2.57", "6.21", "7"]
    for i in range(4):
        x = 740 + (i % 2) * 215; y = 140 + (i // 2) * 180
        d.rounded_rectangle([x, y, x + 195, y + 155], 24, fill=(255, 255, 255, 20), outline=(255, 255, 255, 55), width=2)
        d.text((x + 20, y + 22), labels[i][:18], font=font(17, True), fill=hx(INK))
        d.text((x + 20, y + 62), vals[i], font=font(44, True), fill=hx(ACCENT))
    for i in range(3):
        y = 520 + i * 56
        d.rounded_rectangle([740, y, 1152, y + 44], 14, fill=(255, 255, 255, 16))
        d.rectangle([740, y, 748, y + 44], fill=hx(ACCENT))
        d.rounded_rectangle([766, y + 16, 766 + int((300 - i * 60) * (0.4 + 0.6 * t)), y + 30], 7, fill=hx(ACCENT) + (180,))
    return img
if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.5).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
