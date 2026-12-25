#!/usr/bin/env python3
"""Generate USB Resetter PNG and ICO assets."""

from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
OUT_DIR = ROOT / "windows"
UI_DIR = ROOT / "ui"


def draw_icon(size: int = 256) -> Image.Image:
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    pad = 12
    d.rounded_rectangle(
        [pad, pad, size - pad - 1, size - pad - 1],
        radius=52,
        fill=(16, 19, 26, 255),
        outline=(224, 161, 90, 255),
        width=8,
    )

    body_w = size * 0.34
    body_h = size * 0.42
    cx = size / 2
    top = size * 0.30
    left = cx - body_w / 2
    right = cx + body_w / 2
    bottom = top + body_h
    d.rounded_rectangle(
        [left, top, right, bottom],
        radius=14,
        fill=(224, 161, 90, 255),
    )

    tongue_w = body_w * 0.62
    tongue_h = size * 0.16
    d.rounded_rectangle(
        [cx - tongue_w / 2, top - tongue_h + size * 0.02, cx + tongue_w / 2, top + size * 0.04],
        radius=6,
        fill=(240, 220, 186, 255),
    )
    pin_w = 8
    pin_h = tongue_h * 0.45
    for dx in (-tongue_w * 0.18, tongue_w * 0.18):
        d.rectangle(
            [cx + dx - pin_w / 2, top - tongue_h + size * 0.05, cx + dx + pin_w / 2, top - tongue_h + size * 0.05 + pin_h],
            fill=(16, 19, 26, 255),
        )

    arc_box = [size * 0.22, size * 0.22, size * 0.78, size * 0.78]
    d.arc(arc_box, start=40, end=300, fill=(93, 222, 192, 255), width=14)
    ax, ay = size * 0.70, size * 0.30
    s = size * 0.08
    d.polygon([(ax, ay - s), (ax + s, ay + s * 0.2), (ax - s * 0.15, ay + s * 0.55)], fill=(93, 222, 192, 255))
    return img


def main() -> None:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    UI_DIR.mkdir(parents=True, exist_ok=True)
    master = draw_icon(256)
    sizes = [16, 24, 32, 48, 64, 128, 256]
    ico_path = OUT_DIR / "app.ico"
    master.save(ico_path, format="ICO", sizes=[(s, s) for s in sizes])
    master.save(UI_DIR / "favicon.png")
    master.save(OUT_DIR / "app.png")
    print(f"wrote {ico_path}")


if __name__ == "__main__":
    main()
