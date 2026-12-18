#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
C1 = "#60a5fa"; C2 = "#a78bfa"; TITLE = "ARA 1824 · Sailing Passage Planner"; HERO = "sail"; CARDS = [('TOTAL', '120 nm'), ('PASSAGE', '28.6 h'), ('WATCH SHIFTS', '8')]
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 13, 24)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7+8*y//H, 13+16*y//H, 24+24*y//H))
    d.ellipse([-200, -240, 420, 320], fill=hx(C1)+(52,))
    d.ellipse([840, 430, 1380, 920], fill=hx(C2)+(44,))
    d.rounded_rectangle([48, 36, 640, 92], 28, fill=(255,255,255,18), outline=(255,255,255,45))
    d.text((72, 50), TITLE, font=font(25, True), fill=(238,246,255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i*72
        d.rounded_rectangle([x, 36, x+60, 92], 28, fill=hx(C1) if i == 0 else (255,255,255,20))
        d.text((x+15, 52), lab, font=font(20, True), fill=(10,16,20) if i == 0 else (220,240,250))
    d.rounded_rectangle([48, 130, 720, 690], 34, fill=(255,255,255,14), outline=(255,255,255,48), width=2)
    bob = int(8*math.sin(t*6.28))
    if HERO == "van":
        d.rounded_rectangle([110, 300+bob, 520, 470+bob], 36, fill=(255,255,255,22), outline=hx(C1), width=6)
        d.polygon([(520,340+bob),(640,395+bob),(652,470+bob),(520,470+bob)], fill=(255,255,255,22), outline=hx(C1))
        d.rounded_rectangle([150,335+bob,250,405+bob],14,fill=hx(C2)); d.rounded_rectangle([285,335+bob,385,405+bob],14,fill=hx(C1))
        for cx in (210, 545):
            d.ellipse([cx-42,438+bob,cx+42,522+bob],fill=(8,13,22),outline=hx(C1),width=9)
        for x in range(80, 700, 90): d.line([(x,585),(x+48,585)],fill=(255,255,255,150),width=7)
        d.ellipse([120,180,190,250],fill=hx(C1))
    elif HERO == "ferry":
        d.polygon([(170,420+bob),(620,420+bob),(545,520+bob),(255,520+bob)],fill=(255,255,255,22),outline=hx(C1))
        d.rounded_rectangle([265,320+bob,540,420+bob],20,fill=(255,255,255,20),outline=hx(C2),width=5)
        d.rounded_rectangle([345,245+bob,465,320+bob],16,outline=(255,255,255,170),width=5)
        for x in range(300, 520, 55): d.line([(x,368+bob),(x+30,368+bob)],fill=hx(C1),width=13)
        for yy, col in ((585, C1), (635, C2)):
            pts=[(80+i*8, yy+16*math.sin(i/6+t*7)) for i in range(76)]; d.line(pts,fill=hx(col),width=7)
        d.ellipse([110,165,180,235],fill=hx(C1))
    elif HERO == "sail":
        d.line([(385,150),(385,500)],fill=(255,255,255,200),width=7)
        d.polygon([(400,165),(540,495),(400,495)],fill=(255,255,255,26),outline=hx(C1))
        d.polygon([(370,210),(255,495),(370,495)],fill=(255,255,255,18),outline=hx(C2))
        d.polygon([(215,525),(565,525),(495,580),(285,580)],fill=hx(C1))
        pts=[(90+i*8, 640+14*math.sin(i/6+t*7)) for i in range(76)]; d.line(pts,fill=hx(C2),width=7)
        d.ellipse([585,205,675,295],outline=(255,255,255,140),width=5)
        d.line([(630,220),(630,280)],fill=hx(C1),width=6); d.line([(600,250),(660,250)],fill=hx(C1),width=6)
    elif HERO == "kayak":
        pts=[(90+i*7, 330+120*math.sin(i/13+t*2)) for i in range(88)]
        d.line(pts,fill=hx(C1)+(90,),width=54,joint="curve"); d.line(pts,fill=hx(C2),width=7,joint="curve")
        cx, cy = 390, 330+int(120*math.sin(43/13+t*2))
        d.ellipse([cx-105,cy-26,cx+105,cy+26],fill=hx(C1)); d.ellipse([cx-22,cy-58,cx+22,cy-14],fill=(255,255,255))
        d.line([(cx-80,cy-70),(cx+80,cy+55)],fill=(255,255,255),width=8)
        d.ellipse([cx-118,cy-92,cx-52,cy-58],fill=hx(C2)); d.ellipse([cx+52,cy+38,cx+118,cy+72],fill=hx(C2))
        for x in (140, 620): d.arc([x,540,x+90,620],180,360,fill=(255,255,255,150),width=6)
    else:
        d.rounded_rectangle([365,170,392,620],10,fill=(138,107,69))
        d.polygon([(378,215),(625,215),(672,255),(625,295),(378,295)],fill=hx(C1))
        d.polygon([(378,330),(150,330),(103,370),(150,410),(378,410)],fill=hx(C2))
        d.polygon([(378,445),(575,445),(615,480),(575,515),(378,515)],fill=(240,246,255))
        d.ellipse([105,175,180,250],fill=hx(C2))
        d.polygon([(600,150),(680,260),(520,260)],fill=(255,255,255,30),outline=hx(C1))
        for x in range(80, 700, 90): d.line([(x,655),(x+48,655)],fill=hx(C1),width=7)
    for i, (lab, val) in enumerate(CARDS):
        y = 130 + i*150
        d.rounded_rectangle([756, y, 1152, y+128], 28, fill=(255,255,255,18), outline=(255,255,255,45))
        d.text((786, y+20), lab, font=font(19, True), fill=hx(C1))
        d.text((786, y+54), val, font=font(40, True), fill=(255,255,255))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.3).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__": main()
