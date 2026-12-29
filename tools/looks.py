"""Makes the wood look's pictures from numbers alone: the board without its lines and the two stones.

    python -m pip install numpy pillow
    python tools/looks.py

They are written to internal/ui/look/art. The other two looks are drawn by the app itself.
"""

from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

OUT = Path(__file__).resolve().parents[1] / "internal/ui/look/art"
BOARD = 1620  # a side of the board on a game's page
STONE = 480  # the square a stone is made in, with its shadow round it
RADIUS = 0.435  # of the stone in that square
QUALITY = 93


def smooth(rng, h, w, sy, sx):
    """soft noise, longer in one direction than the other"""
    small = rng.random((max(3, h // sy), max(3, w // sx)))
    im = Image.fromarray((small * 255).astype("uint8")).resize((w, h), Image.BICUBIC)
    return np.asarray(im, float) / 255


def wood(w, h, dark, light, seed, rings):
    """boards with the grain running across"""
    rng = np.random.default_rng(seed)
    y = np.linspace(0, h / 420, h)[:, None]
    bend = smooth(rng, h, w, 160, 700) * 1.1 + smooth(rng, h, w, 60, 420) * 0.25
    ring = (np.sin((y + bend) * rings * 2) + 1) / 2
    fine = smooth(rng, h, w, 2, 130)
    pore = (smooth(rng, h, w, 2, 34) > 0.74) * 0.22
    broad = 0.25 * (smooth(rng, h, w, 200, 500) - 0.5)
    v = 0.25 + 0.42 * ring**1.5 + 0.42 * (fine - 0.5) - pore + broad
    v = np.clip(v, 0, 1)[..., None]
    a, b = np.array(dark, float), np.array(light, float)
    return Image.fromarray((a + (b - a) * v).astype("uint8"))


def board():
    """golden wood, its grain upright, lit from the upper left with its edge turned down a little"""
    k = BOARD
    im = wood(k, k, (206, 142, 54), (240, 190, 104), 21, 6).transpose(Image.ROTATE_90)
    y, x = np.mgrid[0:k, 0:k] / k
    a = np.asarray(im, float) * (1.05 - 0.09 * (x + y) / 2)[..., None]
    edge = np.minimum.reduce([x, y, 1 - x, 1 - y]) * k
    rim = np.clip(edge / 9, 0, 1)
    lit = np.where((x + y) < 1, 1.12, 0.62)
    a = a * (rim + (1 - rim) * lit)[..., None]
    return Image.fromarray(np.clip(a, 0, 255).astype("uint8"))


def stone(black):
    """a lens of slate, else of shell with its lines, over its own shadow"""
    n, r = STONE, RADIUS
    y, x = (np.mgrid[0:n, 0:n] - n / 2 + 0.5) / n
    far = np.hypot(x, y)
    inside = np.clip((r - far) * n, 0, 1)
    h = np.sqrt(np.clip(1 - (far / r) ** 2, 0, 1))
    # the slope grows towards the edge
    nx, ny, nz = x / r * 0.8, y / r * 0.8, h * 0.8 + 0.28
    long = np.sqrt(nx**2 + ny**2 + nz**2)
    nx, ny, nz = nx / long, ny / long, nz / long
    light = np.clip(-0.46 * nx - 0.56 * ny + 0.69 * nz, 0, 1)[..., None]
    shine = np.clip(-0.27 * nx - 0.34 * ny + 0.90 * nz, 0, 1)[..., None]
    if black:
        grain = smooth(np.random.default_rng(6), n, n, 3, 3)[..., None] - 0.5
        out = (np.array([44, 46, 50], float) + 9 * grain) * (0.35 + 0.85 * light) + 130 * shine**26
    else:
        bend = smooth(np.random.default_rng(7), n, n, 160, 160) * 0.05
        line = np.clip(np.sin((x * 0.5 + y + 1.4 * x**2 + bend) * 64), 0, 1)[..., None]
        base = np.array([250, 246, 236], float) - 7 * line * np.array([1, 1.3, 2.0])
        out = base * (0.58 + 0.47 * light) + 40 * shine**30
    shadow = Image.new("L", (n, n), 0)
    q = r * n * 0.985
    ImageDraw.Draw(shadow).ellipse([n / 2 - q + 9, n / 2 - q + 13, n / 2 + q + 9, n / 2 + q + 13], 190)
    shadow = np.asarray(shadow.filter(ImageFilter.GaussianBlur(9)), float) / 255
    alpha = inside + (1 - inside) * shadow
    part = inside[..., None]
    rgb = np.clip(out, 0, 255) * part + np.array([48, 30, 10]) * (1 - part)
    return Image.fromarray(np.dstack([rgb, alpha * 255]).astype("uint8"), "RGBA")


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    board().save(OUT / "board.jpg", quality=QUALITY)
    stone(True).save(OUT / "black.png", optimize=True)
    stone(False).save(OUT / "white.png", optimize=True)
