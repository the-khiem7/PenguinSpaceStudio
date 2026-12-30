"""Render the M8 sketches and the icon sheet to WebP with headless Edge.

Pages are opened over file:// (no server, no port). Each sketch is shot at 1440x900 with device
scale factor 1.0 and 1.15 and at 1008x700 with 1.0, in light and dark.
Writes ../shots/<name>-<width>-<scale>-<theme>.webp and two contact sheets (PNG) in the system temp
folder for the privacy look-through; they are not part of the board.

Run: uvx --from playwright --with pillow python docs/design/m8/tools/render.py [name ...]
"""
import io
import sys
import tempfile
from pathlib import Path

from PIL import Image
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
SK = ROOT / "sketches"
SHOTS = ROOT / "shots"
SIZES = [(1440, 900, 1.0, "100"), (1440, 900, 1.15, "115"), (1008, 700, 1.0, "100")]
QUALITY = 80


def save(png, path):
    im = Image.open(io.BytesIO(png)).convert("RGB")
    im.save(path, "WEBP", quality=QUALITY, method=6)
    return im


def main(only):
    SHOTS.mkdir(exist_ok=True)
    pages = sorted(p for p in SK.glob("*.html") if not only or p.stem in only)
    thumbs = {"light": [], "dark": []}
    with sync_playwright() as pw:
        try:
            browser = pw.chromium.launch(channel="msedge")
        except Exception:
            browser = pw.chromium.launch(channel="chrome")
        for w, h, dsf, tag in SIZES:
            ctx = browser.new_context(viewport={"width": w, "height": h}, device_scale_factor=dsf, locale="en-US", timezone_id="UTC")
            page = ctx.new_page()
            for p in pages:
                for theme in ("light", "dark"):
                    page.goto(p.as_uri() + f"?theme={theme}", wait_until="load")
                    page.evaluate("document.fonts.ready")
                    out = SHOTS / f"{p.stem}-{w}-{tag}-{theme}.webp"
                    im = save(page.screenshot(), out)
                    if w == 1440 and tag == "100":
                        thumbs[theme].append((p.stem, im.resize((360, 225))))
            ctx.close()
        # icon sheet
        ctx = browser.new_context(viewport={"width": 1180, "height": 900}, device_scale_factor=1.0)
        page = ctx.new_page()
        for theme in ("light", "dark"):
            page.goto((ROOT / "icons" / "sheet.html").as_uri() + f"?theme={theme}", wait_until="load")
            save(page.screenshot(full_page=True), SHOTS / f"icons-sheet-{theme}.webp")
        fonts = page.evaluate("""() => { const f = new Set(); for (const el of document.querySelectorAll('*')) f.add(getComputedStyle(el).fontFamily.split(',')[0]); return [...f]; }""")
        ok = page.evaluate("document.fonts.check('14px \"Segoe UI Variable Text\"')")
        print("font families requested:", fonts, "| Segoe UI Variable Text available:", ok)
        ctx.close()
        browser.close()
    if not only:
        for theme, items in thumbs.items():
            cols = 5
            rows = (len(items) + cols - 1) // cols
            sheet = Image.new("RGB", (cols * 360, rows * 225), "#808080")
            for i, (_, im) in enumerate(items):
                sheet.paste(im, ((i % cols) * 360, (i // cols) * 225))
            sheet.save(Path(tempfile.gettempdir()) / f"ps-m8-contact-{theme}.png")
    total = sum(f.stat().st_size for f in SHOTS.glob("*.webp"))
    print(f"{len(list(SHOTS.glob('*.webp')))} WebP files, {total / 1024 / 1024:.1f} MB in {SHOTS.name}/")


if __name__ == "__main__":
    main(set(sys.argv[1:]))
