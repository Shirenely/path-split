"""Build the path-split tray icon: every size drawn for that size.

Why: one big PNG gets resampled down to 16x16 by the OS and turns to mush.
Here each pixel size is rendered on its own; 16/20/24 additionally get a
tightened alpha curve so edges read sharp instead of hazy.

Wails v3 note: hand the tray the .ico, not a .png. Its Windows code picks
the frame closest to the requested size instead of scaling a big image.

Run: python build-icons.py
"""
import struct
from io import BytesIO
from pathlib import Path

from PIL import Image, ImageDraw

HERE = Path(__file__).parent
OUT = HERE.parent.parent / "assets" / "tray"

GOLD = (217, 160, 60, 255)
ARM_DY = 0.44  # fork opening, measured from the centre line
STROKE = 0.17  # stroke weight
SIZES = [16, 20, 24, 32, 48, 64, 128, 256]
SMALL = {16, 20, 24}


def render(size: int, supersample: int = 8) -> Image.Image:
    b = size * supersample
    im = Image.new("RGBA", (b, b), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    w = round(STROKE * b)
    ty, jx, tip = 0.5 * b, 0.46 * b, 0.90 * b
    for seg in (
        [(0.08 * b, ty), (jx, ty)],
        [(jx, ty), (tip, (0.5 - ARM_DY) * b)],
        [(jx, ty), (tip, (0.5 + ARM_DY) * b)],
    ):
        d.line(seg, fill=GOLD, width=w, joint="curve")
        for x, y in (seg[0], seg[-1]):
            d.ellipse([x - w / 2, y - w / 2, x + w / 2, y + w / 2], fill=GOLD)

    bbox = im.getbbox()
    g = im.crop(bbox)
    inner = int(b * 0.94)
    s = inner / max(g.size)
    g = g.resize((round(g.width * s), round(g.height * s)), Image.LANCZOS)
    canvas = Image.new("RGBA", (b, b), (0, 0, 0, 0))
    canvas.paste(g, ((b - g.width) // 2, (b - g.height) // 2), g)
    out = canvas.resize((size, size), Image.LANCZOS)

    if size in SMALL:
        out.putalpha(out.getchannel("A").point(lambda v: 0 if v <= 88 else 255 if v >= 190 else round((v - 88) * 255 / 102)))
    return out


def dib_bytes(im: Image.Image) -> bytes:
    """32bpp BMP frame as stored inside an .ico: XOR bitmap + AND mask."""
    w, h = im.size
    px = im.load()
    xor_rows, and_rows = [], []
    stride = ((w + 31) // 32) * 4
    for y in range(h - 1, -1, -1):  # bottom-up
        row = bytearray()
        mask = bytearray(stride)
        for x in range(w):
            r, g, b, a = px[x, y]
            row += bytes((b, g, r, a))
            if a < 128:
                mask[x // 8] |= 0x80 >> (x % 8)
        xor_rows.append(bytes(row))
        and_rows.append(bytes(mask))
    xor = b"".join(xor_rows)
    and_mask = b"".join(and_rows)
    header = struct.pack("<IiiHHIIiiII", 40, w, h * 2, 1, 32, 0, len(xor) + len(and_mask), 0, 0, 0, 0)
    return header + xor + and_mask


def png_bytes(im: Image.Image) -> bytes:
    buf = BytesIO()
    im.save(buf, format="PNG", optimize=True)
    return buf.getvalue()


def write_ico(frames: dict[int, Image.Image], path: Path) -> None:
    entries = [(s, png_bytes(frames[s]) if s >= 128 else dib_bytes(frames[s])) for s in sorted(frames)]
    header = struct.pack("<HHH", 0, 1, len(entries))
    offset = 6 + 16 * len(entries)
    directory, blobs = b"", b""
    for size, data in entries:
        dim = 0 if size >= 256 else size
        directory += struct.pack("<BBBBHHII", dim, dim, 0, 0, 1, 32, len(data), offset)
        blobs += data
        offset += len(data)
    path.write_bytes(header + directory + blobs)


def preview(frames: dict[int, Image.Image], path: Path, zoom: int = 8) -> None:
    order = [16, 20, 24, 32, 48]
    gap = 26
    width = sum(s * zoom for s in order) + gap * (len(order) + 1)
    block = 48 * zoom
    out = Image.new("RGB", (width, block * 2), (32, 32, 32))
    d = ImageDraw.Draw(out)
    for bg, y0 in (((32, 32, 32), 0), ((243, 243, 243), block)):
        d.rectangle([0, y0, width, y0 + block], fill=bg)
        x = gap
        for s in order:
            t = frames[s].resize((s * zoom, s * zoom), Image.NEAREST)
            out.paste(t, (x, y0 + gap + (48 * zoom - t.height) // 2), t)
            x += t.width + gap
    out.save(path)


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    frames = {s: render(s) for s in SIZES}
    write_ico(frames, OUT / "tray.ico")
    preview(frames, OUT / "preview.png")
    print("done ->", OUT / "tray.ico")
