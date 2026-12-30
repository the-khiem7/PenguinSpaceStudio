"""Measure WCAG 2.x contrast of the text tokens in ../tokens.css on every surface, in both themes.

Translucent surfaces (Mica mode) are composited over an assumed Mica tint range before measuring.
Prints a Markdown table; exit 1 when a body-text pair is under 4.5:1.
Run: uvx python docs/design/m8/tools/contrast.py
"""
import re
import sys
from pathlib import Path

CSS = (Path(__file__).resolve().parent.parent / "tokens.css").read_text(encoding="utf-8")


def tokens(block_selector):
    m = re.search(re.escape(block_selector) + r"\s*\{(.*?)\n\}", CSS, re.S)
    out = {}
    for name, a, b in re.findall(r"--([\w-]+):\s*light-dark\((#[0-9a-fA-F]+),\s*(#[0-9a-fA-F]+)\)", m.group(1)):
        out[name] = (a, b)
    return out


ROOT = tokens(":root")
MICA = tokens('[data-backdrop="mica"]')
SYSTEM = tokens('[data-accent="system"]')


def rgba(h):
    h = h.lstrip("#")
    r, g, b = (int(h[i:i + 2], 16) for i in (0, 2, 4))
    a = int(h[6:8], 16) / 255 if len(h) == 8 else 1.0
    return r, g, b, a


def over(fg, bg):
    r, g, b, a = rgba(fg) if isinstance(fg, str) else fg
    R, G, B, _ = rgba(bg) if isinstance(bg, str) else bg
    return (round(r * a + R * (1 - a)), round(g * a + G * (1 - a)), round(b * a + B * (1 - a)), 1.0)


def lum(c):
    def ch(v):
        v /= 255
        return v / 12.92 if v <= 0.03928 else ((v + 0.055) / 1.055) ** 2.4
    r, g, b, _ = c
    return 0.2126 * ch(r) + 0.7152 * ch(g) + 0.0722 * ch(b)


def ratio(fg, bg):
    l1, l2 = sorted((lum(fg), lum(bg)), reverse=True)
    return (l1 + 0.05) / (l2 + 0.05)


def hexs(c):
    return "#%02x%02x%02x" % c[:3]


# Assumed Mica tint extremes (Mica is the wallpaper, heavily blurred and luminosity-clamped by Windows).
MICA_BASE = {0: ["#e6e9ef", "#f3f3f3"], 1: ["#1c1f24", "#2a2a2a"]}

SURFACES = ["window", "layer", "card", "card-secondary"]
TEXT = [("text-primary", True), ("text-secondary", True), ("text-tertiary", True), ("accent-text", True)]
PAIRS = [  # (fg, bg, is_body_text)
    ("text-on-accent", "accent", True),
    ("text-on-danger", "danger-fill", True),
    ("success", "success-bg", True), ("caution", "caution-bg", True), ("critical", "critical-bg", True),
    ("success", "card", True), ("caution", "card", True), ("critical", "card", True), ("info", "card", True),
    ("text-primary", "success-bg", True), ("text-primary", "caution-bg", True), ("text-primary", "critical-bg", True),
    ("stroke-strong", "card", False), ("focus-outer", "layer", False), ("accent", "card", False),
]

rows, fails = [], []
for t, theme in ((0, "Light"), (1, "Dark")):
    window = ROOT["color-window"][t]
    layer = over(ROOT["color-layer"][t], window)

    def solid(name):
        if name == "window":
            return rgba(window)
        if name == "layer":
            return layer
        return over(ROOT["color-" + name][t], layer)

    for fg, body in TEXT:
        for s in SURFACES:
            bg = solid(s)
            r = ratio(rgba(ROOT["color-" + fg][t]), bg)
            rows.append((theme, "solid", fg, s, ROOT["color-" + fg][t], hexs(bg), r, body))
    for fg, s, body in PAIRS:
        bg = solid(s)
        c = rgba(ROOT["color-" + fg][t])
        if c[3] < 1:
            c = over(c, bg)
        rows.append((theme, "solid", fg, s, ROOT["color-" + fg][t], hexs(bg), ratio(c, bg), body))
    for s in SURFACES:
        bg = solid(s)
        rows.append((theme, "solid, system accent", "accent-text", s, SYSTEM["color-accent-text"][t], hexs(bg), ratio(rgba(SYSTEM["color-accent-text"][t]), bg), True))
    acc = rgba(SYSTEM["color-accent"][t])
    rows.append((theme, "solid, system accent", "text-on-accent", "accent", SYSTEM["color-text-on-accent"][t], hexs(acc), ratio(rgba(SYSTEM["color-text-on-accent"][t]), acc), True))
    # Mica: worst case over the tint range
    for fg, body in TEXT:
        for s in ["window", "layer", "card"]:
            worst = None
            for base in MICA_BASE[t]:
                lay = over(MICA["color-layer"][t], base)
                bg = rgba(base) if s == "window" else lay if s == "layer" else over(MICA["color-card"][t], lay)
                r = ratio(rgba(ROOT["color-" + fg][t]), bg)
                if worst is None or r < worst[0]:
                    worst = (r, bg)
            rows.append((theme, "mica", fg, s, ROOT["color-" + fg][t], hexs(worst[1]), worst[0], body))

print("| Theme | Backdrop | Foreground | Surface | Fg | Bg | Ratio | Need |")
print("|---|---|---|---|---|---|---|---|")
for theme, mode, fg, s, fgv, bgv, r, body in rows:
    need = 4.5 if body else 3.0
    mark = "pass" if r >= need else "FAIL"
    if r < need:
        fails.append((theme, mode, fg, s, r))
    print(f"| {theme} | {mode} | {fg} | {s} | `{fgv}` | `{bgv}` | {r:.2f} | {need} {mark} |")
if fails:
    print("\nFAILS:", fails, file=sys.stderr)
    sys.exit(1)
