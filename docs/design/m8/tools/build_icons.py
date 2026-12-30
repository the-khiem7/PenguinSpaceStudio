"""Build the PenguinSpace M8 icon set.

Every icon is drawn once on the 20 px grid (viewBox 0 0 20 20, 1.5 px stroke, round caps and joins,
currentColor). The 16 px file is the same drawing with coordinates scaled by 0.8 and snapped to a
0.25 px grid, keeping the 1.5 px stroke, so it stays as heavy as the 20 px icon on screen.

Writes  ../icons/20/<name>.svg, ../icons/16/<name>.svg, ../icons/sprite.js (inline <symbol> sprite
for pages opened from file://) and ../icons/sheet.html.
Run: uvx python docs/design/m8/tools/build_icons.py
"""
import math
import re
from pathlib import Path

OUT = Path(__file__).resolve().parent.parent / "icons"


def gear():
    pts = []
    for i in range(8):
        a = i * 45
        for ang, r in ((a - 17, 5.6), (a - 9, 7.4), (a + 9, 7.4), (a + 17, 5.6)):
            t = math.radians(ang - 90)
            pts.append((10 + r * math.cos(t), 10 + r * math.sin(t)))
    return "M" + " L".join(f"{x:.2f} {y:.2f}" for x, y in pts) + " Z"


# name: (group, label, [elements]) ; element = ("path", d) | ("circle", cx, cy, r) | ("dot", cx, cy)
# | ("fillcircle", cx, cy, r) a filled disc with the following elements knocked out of it.
C = ("circle", 10, 10, 7)
ICONS = {
    # pages
    "home": ("Pages", "Home", [("path", "M3.5 8.75 L10 3.25 L16.5 8.75 V15.75 A1.25 1.25 0 0 1 15.25 17 H12.25 V12.5 H7.75 V17 H4.75 A1.25 1.25 0 0 1 3.5 15.75 Z")]),
    "developer-tools": ("Pages", "Developer tools", [("path", "M4.25 3.5 H15.75 A1.75 1.75 0 0 1 17.5 5.25 V14.75 A1.75 1.75 0 0 1 15.75 16.5 H4.25 A1.75 1.75 0 0 1 2.5 14.75 V5.25 A1.75 1.75 0 0 1 4.25 3.5 Z"), ("path", "M8 8 L6 10 L8 12"), ("path", "M12 8 L14 10 L12 12")]),
    "containers": ("Pages", "Containers & WSL", [("path", "M4 5.25 H16 A1.5 1.5 0 0 1 17.5 6.75 V13.25 A1.5 1.5 0 0 1 16 14.75 H4 A1.5 1.5 0 0 1 2.5 13.25 V6.75 A1.5 1.5 0 0 1 4 5.25 Z"), ("path", "M6.5 8 V12"), ("path", "M10 8 V12"), ("path", "M13.5 8 V12")]),
    "projects": ("Pages", "Projects", [("path", "M10 3 L17 6.75 L10 10.5 L3 6.75 Z"), ("path", "M3 10.25 L10 14 L17 10.25"), ("path", "M3 13.75 L10 17.5 L17 13.75")]),
    "history": ("Pages", "History", [("path", "M3.25 10 A6.75 6.75 0 1 0 5.25 5.25"), ("path", "M5.25 2.25 V5.25 H2.25"), ("path", "M10 6.5 V10 L12.5 11.75")]),
    "settings": ("Pages", "Settings", [("path", gear()), ("circle", 10, 10, 2.5)]),
    # actions
    "refresh": ("Actions", "Refresh", [("path", "M16.5 10 A6.5 6.5 0 1 1 14.6 5.4"), ("path", "M15.25 2.25 V5.75 H11.75")]),
    "inspect": ("Actions", "Inspect, search", [("circle", 8.5, 8.5, 5.25), ("path", "M12.25 12.25 L16.75 16.75")]),
    "clean": ("Actions", "Clean", [("path", "M16.5 2.75 L11.5 8.25"), ("path", "M8.25 7.75 L13 11.75 L10.75 17.25 H3.5 Z"), ("path", "M6.5 17.25 L8 13.75"), ("path", "M9 17.25 L10.25 14.5")]),
    "review": ("Actions", "Review", [("path", "M7.5 4 H5.75 A1.25 1.25 0 0 0 4.5 5.25 V16.25 A1.25 1.25 0 0 0 5.75 17.5 H14.25 A1.25 1.25 0 0 0 15.5 16.25 V5.25 A1.25 1.25 0 0 0 14.25 4 H12.5"), ("path", "M8 2.5 H12 A0.5 0.5 0 0 1 12.5 3 V5 A0.5 0.5 0 0 1 12 5.5 H8 A0.5 0.5 0 0 1 7.5 5 V3 A0.5 0.5 0 0 1 8 2.5 Z"), ("path", "M7.5 11.25 L9.25 13 L12.75 9.5")]),
    "cancel": ("Actions", "Cancel, stop", [C, ("path", "M5.05 14.95 L14.95 5.05")]),
    "close": ("Actions", "Close, dismiss", [("path", "M5 5 L15 15"), ("path", "M15 5 L5 15")]),
    "external": ("Actions", "Open outside the app", [("path", "M11.5 3.5 H16.5 V8.5"), ("path", "M16.5 3.5 L9.5 10.5"), ("path", "M14.5 11.5 V15.25 A1.25 1.25 0 0 1 13.25 16.5 H4.75 A1.25 1.25 0 0 1 3.5 15.25 V6.75 A1.25 1.25 0 0 1 4.75 5.5 H8.5")]),
    "copy": ("Actions", "Copy details", [("path", "M7.5 6 H15 A1.5 1.5 0 0 1 16.5 7.5 V16 A1.5 1.5 0 0 1 15 17.5 H7.5 A1.5 1.5 0 0 1 6 16 V7.5 A1.5 1.5 0 0 1 7.5 6 Z"), ("path", "M13.5 3.5 A1 1 0 0 0 12.5 2.5 H5 A1.5 1.5 0 0 0 3.5 4 V12.5 A1 1 0 0 0 4.5 13.5")]),
    "more": ("Actions", "More", [("dot", 4.75, 10), ("dot", 10, 10), ("dot", 15.25, 10)]),
    "chevron-right": ("Actions", "Chevron right", [("path", "M7.75 4.75 L13 10 L7.75 15.25")]),
    "chevron-down": ("Actions", "Chevron down", [("path", "M4.75 7.75 L10 13 L15.25 7.75")]),
    "check": ("Actions", "Check", [("path", "M4.25 10.5 L8 14.25 L15.75 6.25")]),
    "back": ("Actions", "Back", [("path", "M16 10 H4.5"), ("path", "M9 5 L4 10 L9 15")]),
    "menu": ("Actions", "Navigation menu", [("path", "M3.5 5.5 H16.5"), ("path", "M3.5 10 H16.5"), ("path", "M3.5 14.5 H16.5")]),
    # states
    "info": ("States", "Info", [C, ("path", "M10 9.25 V14"), ("dot", 10, 6.5)]),
    "success": ("States", "Success", [C, ("path", "M6.75 10.25 L9 12.5 L13.25 8")]),
    "warning": ("States", "Warning", [("path", "M8.7 3.75 A1.5 1.5 0 0 1 11.3 3.75 L17.3 14.75 A1.5 1.5 0 0 1 16 17 H4 A1.5 1.5 0 0 1 2.7 14.75 Z"), ("path", "M10 8 V11.5"), ("dot", 10, 14)]),
    "error": ("States", "Error", [C, ("path", "M7.5 7.5 L12.5 12.5"), ("path", "M12.5 7.5 L7.5 12.5")]),
    "lock": ("States", "In use, locked", [("path", "M6 9 H14 A1.5 1.5 0 0 1 15.5 10.5 V15.5 A1.5 1.5 0 0 1 14 17 H6 A1.5 1.5 0 0 1 4.5 15.5 V10.5 A1.5 1.5 0 0 1 6 9 Z"), ("path", "M7 9 V6.5 A3 3 0 0 1 13 6.5 V9"), ("path", "M10 12 V14")]),
    "info-filled": ("States", "Info, InfoBar", [("fillcircle", 10, 10, 7.75), ("knock", "M10 9.25 V14"), ("knockdot", 10, 6.5)]),
    "success-filled": ("States", "Success, InfoBar", [("fillcircle", 10, 10, 7.75), ("knock", "M6.75 10.25 L9 12.5 L13.25 8")]),
    "warning-filled": ("States", "Warning, InfoBar", [("fillpath", "M8.7 3.75 A1.5 1.5 0 0 1 11.3 3.75 L17.3 14.75 A1.5 1.5 0 0 1 16 17 H4 A1.5 1.5 0 0 1 2.7 14.75 Z"), ("knock", "M10 8 V11.5"), ("knockdot", 10, 14)]),
    "error-filled": ("States", "Error, InfoBar", [("fillcircle", 10, 10, 7.75), ("knock", "M7.5 7.5 L12.5 12.5"), ("knock", "M12.5 7.5 L7.5 12.5")]),
    # things
    "folder": ("Things", "Folder", [("path", "M2.75 15 V5.25 A1.5 1.5 0 0 1 4.25 3.75 H7.6 L9.35 5.75 H15.75 A1.5 1.5 0 0 1 17.25 7.25 V15 A1.5 1.5 0 0 1 15.75 16.5 H4.25 A1.5 1.5 0 0 1 2.75 15 Z"), ("path", "M2.75 8.5 H17.25")]),
    "drive": ("Things", "Drive", [("path", "M4.25 5.5 H15.75 A1.5 1.5 0 0 1 17.25 7 V13 A1.5 1.5 0 0 1 15.75 14.5 H4.25 A1.5 1.5 0 0 1 2.75 13 V7 A1.5 1.5 0 0 1 4.25 5.5 Z"), ("path", "M2.75 11 H17.25"), ("dot", 14.25, 12.75)]),
    "mark": ("Things", "PenguinSpace mark", [("path", "M10 2.5 C6.75 2.5 5.25 5.25 5.25 9 C5.25 12.5 4.25 14.75 3.5 16.5 C5.25 17.25 7.5 17.5 10 17.5 C12.5 17.5 14.75 17.25 16.5 16.5 C15.75 14.75 14.75 12.5 14.75 9 C14.75 5.25 13.25 2.5 10 2.5 Z"), ("path", "M10 8 C8.5 8 7.75 9.75 7.75 12 C7.75 14.25 8.75 15.5 10 15.5 C11.25 15.5 12.25 14.25 12.25 12 C12.25 9.75 11.5 8 10 8 Z"), ("dot", 8.5, 5.75), ("dot", 11.5, 5.75)]),
}

NUM = re.compile(r"-?\d*\.?\d+")


def snap(v, k):
    return round(v * k * 4) / 4 if k != 1 else v


def fmt(v):
    s = f"{v:.2f}".rstrip("0").rstrip(".")
    return s if s != "-0" else "0"


def scale_path(d, k):
    if k == 1:
        return d
    out, cmd, args = [], None, []
    tokens = re.findall(r"[A-Za-z]|-?\d*\.?\d+", d)

    def flush():
        if cmd is None:
            return
        if cmd in "Zz":
            out.append("Z")
            return
        if cmd == "A":
            vals = []
            for i, a in enumerate(args):
                j = i % 7
                vals.append(fmt(snap(float(a), k)) if j in (0, 1, 5, 6) else fmt(float(a)))
        else:
            vals = [fmt(snap(float(a), k)) for a in args]
        out.append(cmd + " ".join(vals))

    for t in tokens:
        if t.isalpha():
            flush()
            cmd, args = t, []
        else:
            args.append(t)
    flush()
    return " ".join(out)


def body(name, k, uid):
    """Return the inner SVG markup of an icon at scale k. uid keeps mask ids unique inside a sprite."""
    els, knocks, fill = ICONS[name][2], [], None
    parts = []
    for e in els:
        kind = e[0]
        if kind == "path":
            parts.append(f'<path d="{scale_path(e[1], k)}"/>')
        elif kind == "circle":
            parts.append(f'<circle cx="{fmt(snap(e[1], k))}" cy="{fmt(snap(e[2], k))}" r="{fmt(snap(e[3], k))}"/>')
        elif kind == "dot":
            x, y = fmt(snap(e[1], k)), fmt(snap(e[2], k))
            parts.append(f'<path d="M{x} {y} L{x} {float(y) + 0.01:.2f}" stroke-width="2"/>')
        elif kind == "fillcircle":
            fill = f'<circle cx="{fmt(snap(e[1], k))}" cy="{fmt(snap(e[2], k))}" r="{fmt(snap(e[3], k))}"'
        elif kind == "fillpath":
            fill = f'<path d="{scale_path(e[1], k)}" stroke-linejoin="round"'
        elif kind == "knock":
            knocks.append(f'<path d="{scale_path(e[1], k)}"/>')
        elif kind == "knockdot":
            x, y = fmt(snap(e[1], k)), fmt(snap(e[2], k))
            knocks.append(f'<path d="M{x} {y} L{x} {float(y) + 0.01:.2f}" stroke-width="2"/>')
    if fill:
        mid = f"m-{uid}"
        size = 20 if k == 1 else 16
        return (f'<mask id="{mid}" maskUnits="userSpaceOnUse" x="0" y="0" width="{size}" height="{size}">'
                f'<rect width="{size}" height="{size}" fill="#fff"/>'
                f'<g fill="none" stroke="#000" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">{"".join(knocks)}</g></mask>'
                f'{fill} fill="currentColor" stroke="currentColor" stroke-width="1" mask="url(#{mid})"/>')
    return "".join(parts)


def svg(name, size):
    k = 1 if size == 20 else 0.8
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {size} {size}" width="{size}" height="{size}" fill="none" '
            f'stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">'
            f'{body(name, k, f"{name}-{size}")}</svg>\n')


def main():
    for size in (16, 20):
        (OUT / str(size)).mkdir(parents=True, exist_ok=True)
        for name in ICONS:
            (OUT / str(size) / f"{name}.svg").write_text(svg(name, size), encoding="utf-8")
    symbols = []
    for size in (16, 20):
        k = 1 if size == 20 else 0.8
        for name in ICONS:
            symbols.append(f'<symbol id="i{size}-{name}" viewBox="0 0 {size} {size}" fill="none" stroke="currentColor" stroke-width="1.5" '
                           f'stroke-linecap="round" stroke-linejoin="round">{body(name, k, f"s-{name}-{size}")}</symbol>')
    sprite = '<svg xmlns="http://www.w3.org/2000/svg" style="position:absolute;width:0;height:0;overflow:hidden" aria-hidden="true">' + "".join(symbols) + "</svg>"
    js = ("// Generated by tools/build_icons.py. Injects the icon sprite so <svg><use href=\"#i20-home\"/></svg> works from file://.\n"
          "(function () { var d = document.createElement('div'); d.innerHTML = " + repr(sprite).replace("\\'", "'") +
          "; document.body.insertBefore(d.firstChild, document.body.firstChild); })();\n")
    # repr gives single quotes; the sprite has no single quotes, so it is a valid JS string
    (OUT / "sprite.js").write_text(js, encoding="utf-8")

    groups = {}
    for name, (group, label, _) in ICONS.items():
        groups.setdefault(group, []).append((name, label))
    cells = []
    for group, items in groups.items():
        cells.append(f'<h2 class="type-subtitle">{group}</h2><div class="grid">')
        for name, label in items:
            cells.append(f'<figure><div class="pair"><svg class="s20"><use href="#i20-{name}"/></svg><svg class="s16"><use href="#i16-{name}"/></svg>'
                         f'<svg class="s20 accent"><use href="#i20-{name}"/></svg></div>'
                         f'<figcaption><b>{label}</b><code>{name}</code></figcaption></figure>')
        cells.append("</div>")
    sheet = f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<title>PenguinSpace icons</title>
<!-- Generated by tools/build_icons.py. ?theme=light|dark. Each cell: 20 px, 16 px, 20 px in the accent colour. -->
<link rel="stylesheet" href="../tokens.css">
<style>
body {{ margin: 0; background: var(--color-window); color: var(--color-text-primary); font: var(--type-body-weight) var(--type-body-size)/var(--type-body-line) var(--font-text); }}
main {{ padding: 32px 40px 40px; max-width: 1180px; }}
h1 {{ margin: 0 0 4px; }} h2 {{ margin: 28px 0 12px; }}
p {{ margin: 0; color: var(--color-text-secondary); }}
.grid {{ display: grid; grid-template-columns: repeat(auto-fill, minmax(168px, 1fr)); gap: 8px; }}
figure {{ margin: 0; padding: 14px 14px 12px; background: var(--color-card); border: 1px solid var(--color-stroke-card); border-radius: var(--radius-overlay); }}
.pair {{ display: flex; align-items: center; gap: 16px; height: 28px; }}
.s20 {{ width: 20px; height: 20px; }} .s16 {{ width: 16px; height: 16px; }}
.accent {{ color: var(--color-accent-text); }}
figcaption {{ margin-top: 10px; display: grid; gap: 2px; }}
figcaption b {{ font-weight: 600; }}
code {{ font: 12px/16px var(--font-mono); color: var(--color-text-secondary); }}
.big {{ display: flex; gap: 24px; margin-top: 20px; padding: 16px; background: var(--color-card); border: 1px solid var(--color-stroke-card); border-radius: var(--radius-overlay); }}
.big svg {{ width: 40px; height: 40px; }}
</style>
</head>
<body>
<script>document.documentElement.dataset.theme = new URLSearchParams(location.search).get("theme") === "dark" ? "dark" : "light";</script>
<script src="sprite.js"></script>
<main>
<h1 class="type-title">PenguinSpace icons</h1>
<p>Own SVG set, 20 px and 16 px grid, 1.5 px stroke, currentColor. Files in <code>icons/20/</code> and <code>icons/16/</code>. Filled status icons are for InfoBars.</p>
{"".join(cells)}
<h2 class="type-subtitle">20 px drawn at 2x, to check the grid</h2>
<div class="big">{"".join(f'<svg viewBox="0 0 20 20"><use href="#i20-{n}"/></svg>' for n in ICONS)}</div>
</main>
</body>
</html>
"""
    (OUT / "sheet.html").write_text(sheet, encoding="utf-8")
    print(f"{len(ICONS)} icons x 2 sizes written to {OUT.name}/")


if __name__ == "__main__":
    main()
