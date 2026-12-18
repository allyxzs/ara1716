#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic): breath ribbon."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#fb923c"; TITLE = "Yoga Flow Planner"
SUB = "Sequences by level, focus and duration, paced by breath."; N = "1716"
def rgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
A = rgb(ACCENT); BG = (20, 12, 6); CARD = (43, 26, 12); TXT = (255, 247, 237); MUT = (214, 180, 143)
def font(s, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, s) if os.path.exists(p) else ImageFont.load_default()
HOLDS = [60, 60] + [50]*24 + [60, 180]
def frame(t=1.0):
    W, H = 1200, 750; im = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(im, "RGBA")
    for i in range(28):
        d.ellipse([-220+i*6, -260+i*4, 280-i*2, 240-i*2], fill=A+(7,))
    d.rounded_rectangle([48, 44, W-48, H-44], 32, fill=CARD+(235,), outline=A+(120,), width=2)
    d.text((88, 80), f"ARA {N}", font=font(26, True), fill=A)
    d.text((88, 118), TITLE, font=font(52, True), fill=TXT)
    d.text((88, 186), SUB, font=font(25), fill=MUT)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = W-330+i*78; d.rounded_rectangle([x, 78, x+62, 118], 20, fill=A+(255,) if i == 0 else (64, 38, 18, 255))
        d.text((x+16, 87), lab, font=font(20, True), fill=(67, 20, 7) if i == 0 else TXT)
    x0, x1, cy = 96, W-96, 420
    n = len(HOLDS); shown = max(2, int(round(n*t)))
    pts = [(x0+i*(x1-x0)/(n-1), cy-95*math.sin(i/2.4)*(0.45+0.55*HOLDS[i]/180)) for i in range(shown)]
    if len(pts) > 1:
        d.line(pts, fill=A+(210,), width=22, joint="curve")
    for i, (x, y) in enumerate(pts):
        r = 7+13*HOLDS[i]/180
        d.ellipse([x-r, y-r, x+r, y+r], fill=(255, 247, 237), outline=A, width=3)
    # breath orb
    orb_r = 34+30*t
    d.ellipse([W-210-orb_r, 300-orb_r, W-210+orb_r, 300+orb_r], fill=A+(150,), outline=A+(255,), width=2)
    d.text((W-252, 386), "inhale", font=font(20, True), fill=MUT)
    for i, (lab, val) in enumerate([("Total time", "26:00"), ("Poses", "28"), ("Breaths", "187")]):
        x = 88+i*348; d.rounded_rectangle([x, 612, x+316, 690], 20, fill=(30, 18, 8), outline=(107, 61, 22))
        d.text((x+22, 626), lab, font=font(19), fill=MUT); d.text((x+22, 650), val, font=font(32, True), fill=TXT)
    return im
if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(0.15+0.85*i/11) for i in range(12)] + [frame(1.0)]*4
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
