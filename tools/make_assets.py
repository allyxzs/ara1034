#!/usr/bin/env python3
"""Generate print.png and demo.gif for ARA 1034 (dark turquoise glass lab UI).
Deterministic: same curves as the Go model demo scenario, recomputed here."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")

BG = (4, 22, 19)
GLASS = (13, 46, 41)
BORDER = (45, 120, 110)
TEXT = (230, 255, 249)
MUTED = (159, 216, 204)
ACCENT = (45, 212, 191)
LIME = (182, 240, 156)
BASE = (91, 122, 114)


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
    ]
    for n in names:
        if os.path.exists(n):
            return ImageFont.truetype(n, size)
    return ImageFont.load_default()


def trajectory(area, conn, pressure=0.28, years=30, s0=42.0, cap=260.0, j0=0.58):
    area_factor = area / (area + 25)
    k = cap * (0.35 + 0.65 * area_factor) * (1 - 0.45 * pressure) * (0.75 + 0.25 * conn)
    r = max(0.01, min(0.35, 0.06 + 0.14 * conn + 0.08 * area_factor - 0.05 * pressure))
    j_target = max(0.05, min(0.98, 0.35 + 0.55 * conn - 0.35 * pressure + 0.15 * area_factor))
    s, j, out = s0, j0, []
    for _ in range(years + 1):
        out.append((s, j * math.log(max(s, 1))))
        s = max(1.0, s + r * s * (1 - s / k))
        j = j + 0.08 * (j_target - j)
    return out, k


REST, K = trajectory(85, 0.72)
NOACT, _ = trajectory(0, 0.72 * 0.35)


def draw_frame(w, h, frac, title="ARA 1034 — Biodiversity Lab"):
    img = Image.new("RGB", (w, h), BG)
    d = ImageDraw.Draw(img, "RGBA")
    # glow blobs
    d.ellipse([w * 0.62, -h * 0.45, w * 1.15, h * 0.35], fill=(45, 212, 191, 42))
    d.ellipse([-w * 0.25, h * 0.7, w * 0.3, h * 1.3], fill=(182, 240, 156, 30))
    pad = int(w * 0.045)
    # logo tile + header
    d.rounded_rectangle([pad, pad, pad + 54, pad + 54], 15, fill=(13, 148, 136))
    d.text((pad + 27, pad + 27), "1034", font=font(17, True), fill=TEXT, anchor="mm")
    d.text((pad + 70, pad + 4), title, font=font(30, True), fill=TEXT)
    d.text((pad + 70, pad + 42), "Restoration simulator · richness & Shannon over the years",
           font=font(16), fill=MUTED)
    # language pills
    px = w - pad - 176
    d.rounded_rectangle([px, pad, px + 176, pad + 40], 20, fill=GLASS, outline=BORDER)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        cx = px + 30 + i * 58
        if i == 0:
            d.rounded_rectangle([cx - 24, pad + 5, cx + 24, pad + 35], 15, fill=ACCENT)
            d.text((cx, pad + 20), lab, font=font(15, True), fill=(3, 33, 28), anchor="mm")
        else:
            d.text((cx, pad + 20), lab, font=font(15, True), fill=MUTED, anchor="mm")
    # chart card
    cy0 = pad + 84
    chart_h = int(h * 0.52)
    d.rounded_rectangle([pad, cy0, w - pad, cy0 + chart_h], 22, fill=GLASS, outline=BORDER)
    d.text((pad + 24, cy0 + 18), "Restoration vs. no action", font=font(19, True), fill=TEXT)
    ml, mr, mt, mb = pad + 64, w - pad - 28, cy0 + 62, cy0 + chart_h - 44
    max_y = K * 1.12
    max_s = max(v[1] for v in REST) * 1.15

    def X(year):
        return ml + (mr - ml) * year / 30

    def Y(v):
        return mt + (mb - mt) * (1 - v / max_y)

    def YS(v):
        return mt + (mb - mt) * (1 - v / max_s)

    for i in range(5):
        v = max_y * i / 4
        d.line([ml, Y(v), mr, Y(v)], fill=(255, 255, 255, 30))
        d.text((ml - 10, Y(v)), f"{v:.0f}", font=font(13), fill=MUTED, anchor="rm")
    for year in range(0, 31, 5):
        d.text((X(year), mb + 10), str(year), font=font(13), fill=MUTED, anchor="ma")
    n = max(2, int(len(REST) * frac))
    for series, yf, color, width in [
        (NOACT, Y, BASE, 3),
        ([(0, v[1]) for v in REST], YS, LIME, 3),
        (REST, Y, ACCENT, 5),
    ]:
        pts = [(X(i), yf(series[i][0] if yf is Y else series[i][1])) for i in range(n)]
        if len(pts) > 1:
            d.line(pts, fill=color, width=width, joint="curve")
    last = REST[n - 1]
    lx, ly = X(n - 1), Y(last[0])
    d.ellipse([lx - 7, ly - 7, lx + 7, ly + 7], fill=ACCENT)
    d.text((lx - 12, ly - 16), f"{last[0]:.0f} species · H' {last[1]:.2f}",
           font=font(17, True), fill=TEXT, anchor="ra")
    # stat cards
    sy = cy0 + chart_h + 18
    stats = [
        (f"{REST[-1][0]:.0f}", "Final richness — restoration"),
        (f"{REST[-1][1]:.2f}", "Final Shannon index"),
        (f"{NOACT[-1][0]:.0f}", "Final richness — no action"),
        (f"+{(REST[-1][0] / NOACT[-1][0] - 1) * 100:.0f}%", "Gain vs. no action"),
    ]
    cw = (w - 2 * pad - 3 * 14) / 4
    for i, (num, lab) in enumerate(stats):
        x0 = pad + i * (cw + 14)
        d.rounded_rectangle([x0, sy, x0 + cw, sy + 96], 18, fill=GLASS, outline=BORDER)
        d.text((x0 + 18, sy + 14), num, font=font(36, True), fill=ACCENT)
        d.text((x0 + 18, sy + 60), lab, font=font(13), fill=MUTED)
    d.text((pad, h - pad + 6),
           "Local & private · 127.0.0.1:10340 · simplified illustrative model, not an ecological forecast",
           font=font(14), fill=MUTED)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    print_img = draw_frame(1280, 800, 1.0)
    print_img.save(os.path.join(ASSETS, "print.png"))
    frames = [draw_frame(960, 600, (i + 1) / 24) for i in range(24)]
    frames += [frames[-1]] * 6
    frames[0].save(
        os.path.join(ASSETS, "demo.gif"),
        save_all=True,
        append_images=frames[1:],
        duration=110,
        loop=0,
    )
    print("assets written: print.png, demo.gif")


if __name__ == "__main__":
    main()
