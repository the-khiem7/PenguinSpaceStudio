"""Shoot the M8 headless UI gallery.

Usage (from the repository root, after building the mocked frontend with
vite.gallery.mjs into a temporary folder):

    uvx --from playwright --with pillow python docs/ui-review/m8/harness/shoot.py <dist> docs/ui-review/m8 [state,state,...]

With a comma-separated list of state ids only those states are shot again; the
other shots and their gallery.json records are kept as they are.

The real frontend/src is rendered in headless Microsoft Edge with every backend
call answered by mock-backend.ts. Requests are answered from <dist> through
Playwright routing, so no local server runs. en-US, UTC, and a fixed clock.
Every shot's visible text is checked for milestone names, raw errors and
internal IDs; a failed check is listed in gallery.json and makes the run exit 1.
"""

import io
import json
import mimetypes
import pathlib
import re
import sys
from datetime import datetime, timezone

from PIL import Image
from playwright.sync_api import sync_playwright

DIST = pathlib.Path(sys.argv[1]).resolve()
OUT = pathlib.Path(sys.argv[2]).resolve()
ONLY = set(sys.argv[3].split(",")) if len(sys.argv) > 3 and sys.argv[3] else None
SHOTS = OUT / "shots"
BASE = "http://gallery.local/"
NOW = datetime(2026, 12, 31, 10, 30, tzinfo=timezone.utc)
TYPES = {".js": "text/javascript", ".css": "text/css", ".html": "text/html", ".svg": "image/svg+xml"}

FORBIDDEN = [
    (r"\bM[0-9]+(\.[0-9]+)?\b", "milestone name"),
    (r"\b[a-z]+\.[a-z]+(?:-[a-z]+)+\b|\b(?:pip|fixture)\.cache\b", "provider ID"),
    (r"measured-logical|estimated-logical|measured-physical|\bunavailable\b|Unavailable", "measurement kind"),
    (r"plan-|review-0001|rm-plan|net-plan|sha256", "plan or object ID"),
    (r"Error:|exited with status|SQLITE_BUSY|being used by another process|error during connect|home directory|AppService", "raw error"),
]


def nav(page, label):
    page.get_by_role("navigation").get_by_role("button", name=label, exact=True).click()


def click(page, name, scope=None):
    (scope or page).get_by_role("button", name=name, exact=True).first.click()


def dev_scan(page):
    nav(page, "Developer tools")
    page.locator('[data-page="developer-tools"]').get_by_role("button", name="Scan caches", exact=True).first.click()
    page.get_by_text("Downloads again when needed").filter(visible=True).first.wait_for()


def dev_select(page):
    dev_scan(page)
    for name in ["npm cache", "Go build cache", "Bun global cache"]:
        page.get_by_label(name, exact=True).check()


def dev_dialog(page):
    dev_select(page)
    click(page, "Clean 3 caches")
    page.get_by_role("dialog").wait_for()


def dev_results(page):
    dev_dialog(page)
    page.get_by_role("dialog").get_by_role("button", name="Clean 3 caches").click()
    page.get_by_text("Measured after cleanup").filter(visible=True).first.wait_for()


def home_typical(page):
    dev_scan(page)
    nav(page, "Home")


def containers(page):
    nav(page, "Containers & WSL")
    page.get_by_text("Docker is running").filter(visible=True).first.wait_for()
    click(page, "Show web-shop")


def containers_dialog(page):
    containers(page)
    click(page, "Remove…")
    page.get_by_role("dialog").wait_for()


def projects_measured(page):
    nav(page, "Projects")
    page.get_by_text("Generated folders").filter(visible=True).first.wait_for()
    page.locator('[data-page="projects"]').get_by_role("button", name="Measure", exact=True).click()
    page.get_by_text("full count").filter(visible=True).first.wait_for()


def projects_measuring(page):
    nav(page, "Projects")
    page.get_by_text("Generated folders").filter(visible=True).first.wait_for()
    page.locator('[data-page="projects"]').get_by_role("button", name="Measure", exact=True).click()


def projects_removal(page):
    projects_measured(page)
    page.locator('[data-page="projects"]').get_by_role("button", name="Remove…").first.click()
    page.get_by_role("dialog").get_by_role("button", name="Remove folder").click()
    page.get_by_text("wasn't fully removed").filter(visible=True).first.wait_for()


def settings_root_error(page):
    nav(page, "Settings")
    click(page, "Change…")
    page.get_by_label("Projects folder path").fill("C:\\Users\\dev")
    click(page, "Use this folder")
    page.get_by_text("Your user folder is too wide").filter(visible=True).first.wait_for()


def go(label):
    return lambda page: nav(page, label)


# id, flags, steps, description, compact (also shoot 1008 x 700)
STATES = [
    ("home-starting", "startNever", None, "Home while the local service starts: ring and skeletons", False),
    ("home-first-run", "first", None, "Home on an empty profile: one Scan caches action", True),
    ("home-typical", "", home_typical, "Home after a scan: hero total, Safe estimate, in-use count, tiles, largest items", True),
    ("dev-first-run", "", go("Developer tools"), "Developer tools before the first scan (empty state)", False),
    ("dev-scanning", "reviewNever", lambda p: (nav(p, "Developer tools"), click(p, "Scan caches")), "Developer tools while scanning (loading)", False),
    ("dev-list", "", dev_select, "Cache list grouped by recovery cost, three caches selected by the user, uv in use (lock note and InfoBar), sccache possibly in use, Known after", True),
    ("dev-details", "", lambda p: (dev_scan(p), click(p, "Show details for npm cache")), "A cache row with its details open", False),
    ("dev-dialog", "", dev_dialog, "Cleanup review as a ContentDialog", True),
    ("dev-cleaning", "cleanNever", lambda p: (dev_dialog(p), p.get_by_role("dialog").get_by_role("button", name="Clean 3 caches").click()), "Cleaning in progress", False),
    ("dev-results", "", dev_results, "Results: freed, skipped, failed, per-cache table, drive free space footnote", False),
    ("dev-scan-error", "reviewError", lambda p: (nav(p, "Developer tools"), click(p, "Scan caches"), p.get_by_text("The scan didn't finish.").filter(visible=True).first.wait_for()), "Scan error: sentence, Retry, Details (closed)", False),
    ("containers", "", containers, "Containers & WSL: Docker running, tiles, Compose projects, WSL disks", True),
    ("containers-loading", "dockerNever,wslNever", go("Containers & WSL"), "Containers & WSL while Docker and WSL are read", False),
    ("containers-docker-off", "dockerOff", lambda p: (nav(p, "Containers & WSL"), p.get_by_text("Docker Desktop isn't running.").filter(visible=True).first.wait_for()), "Docker not running: caution InfoBar with Retry", False),
    ("containers-network-dialog", "", containers_dialog, "Remove an unused Compose network (dialog)", False),
    ("projects-no-root", "noRoot", go("Projects"), "Projects without a saved folder (empty state)", False),
    ("projects-loading", "projectsNever", go("Projects"), "Projects discovery running on page open (loading)", False),
    ("projects", "", projects_measured, "Projects list and detail; discovery ran on open, web-shop measured", True),
    ("projects-measuring", "measureNever", projects_measuring, "Measuring a project", False),
    ("projects-removal-blocked", "removalBlocked", projects_removal, "Folder removal stopped by a file in use (error)", False),
    ("history", "", go("History"), "History: what, date, freed", True),
    ("history-empty", "historyEmpty", go("History"), "History with no cleanups (empty state)", False),
    ("history-loading", "historyNever", go("History"), "History loading", False),
    ("history-error", "historyError", lambda p: (nav(p, "History"), p.get_by_text("History couldn't be loaded.").filter(visible=True).first.wait_for()), "History error: sentence, Retry, Details (closed)", False),
    ("settings", "", go("Settings"), "Settings rows, saved as they change", True),
    ("settings-root-error", "", settings_root_error, "A rejected projects folder shown at the field", False),
]


def route(request_route):
    url = request_route.request.url
    path = url.split("?")[0].split("#")[0][len(BASE):] or "index.html"
    target = DIST / path
    if target.is_file():
        request_route.fulfill(body=target.read_bytes(), content_type=TYPES.get(target.suffix, mimetypes.guess_type(target.name)[0] or "application/octet-stream"))
    else:
        request_route.fulfill(status=404, body="")


def check(page):
    text = page.evaluate("document.body.innerText")
    problems = []
    for pattern, label in FORBIDDEN:
        for match in re.finditer(pattern, text):
            problems.append(f"{label}: {match.group(0)!r}")
    if page.locator(".eyebrow").count():
        problems.append("eyebrow element present")
    overflow = page.evaluate("[...document.querySelectorAll('.scroll')].filter(e => e.offsetParent && e.scrollWidth > e.clientWidth + 1).length")
    if overflow:
        problems.append(f"horizontal overflow in {overflow} scroll area(s)")
    return problems


def main():
    SHOTS.mkdir(parents=True, exist_ok=True)
    known = {state[0] for state in STATES}
    if ONLY is not None and not ONLY <= known:
        sys.exit(f"unknown state id(s): {', '.join(sorted(ONLY - known))}")
    kept = []
    if ONLY is None:
        for old in SHOTS.glob("*.webp"):
            old.unlink()
    else:
        kept = [r for r in json.loads((OUT / "gallery.json").read_text(encoding="utf-8"))["shots"] if r["id"] not in ONLY]
    records = []
    failures = sum(1 for r in kept if r["problems"])
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel="msedge", headless=True)
        for state_id, state_flags, steps, description, compact in STATES:
            if ONLY is not None and state_id not in ONLY:
                continue
            sizes = [(1440, 900, "")] + ([(1008, 700, "-1008")] if compact else [])
            for width, height, suffix in sizes:
                for theme in ["light", "dark"]:
                    context = browser.new_context(viewport={"width": width, "height": height}, color_scheme=theme, locale="en-US", timezone_id="UTC", device_scale_factor=1)
                    context.route("http://gallery.local/**", route)
                    page = context.new_page()
                    page.clock.set_fixed_time(NOW)
                    errors = []
                    page.on("pageerror", lambda error: errors.append(str(error)))
                    page.goto(f"{BASE}index.html?s={state_flags}")
                    page.locator(".nav").wait_for()
                    page.wait_for_timeout(250)
                    if steps:
                        steps(page)
                    page.evaluate("document.querySelectorAll('.scroll').forEach(e => e.scrollTop = 0)")
                    page.wait_for_timeout(350)
                    problems = check(page) + [f"page error: {error}" for error in errors]
                    name = f"{state_id}{suffix}-{theme}.webp"
                    png = page.screenshot(animations="disabled")
                    Image.open(io.BytesIO(png)).convert("RGB").save(SHOTS / name, "WEBP", quality=78, method=6)
                    records.append({"id": state_id, "file": f"shots/{name}", "theme": theme, "size": f"{width}x{height}", "description": description, "problems": problems})
                    if problems:
                        failures += 1
                        print(f"FAIL {name}: {problems}")
                    else:
                        print(f"ok   {name}")
                    context.close()
        browser.close()
    order = [state[0] for state in STATES]
    records = sorted(kept + records, key=lambda r: (order.index(r["id"]), r["size"] != "1440x900", r["theme"] != "light"))
    (OUT / "gallery.json").write_text(json.dumps({"clock": NOW.isoformat(), "shots": records}, indent=2), encoding="utf-8")
    cards = "\n".join(
        f'<figure><a href="{r["file"]}"><img loading="lazy" src="{r["file"]}" alt="{r["id"]} {r["theme"]} {r["size"]}"></a>'
        f'<figcaption><b>{r["id"]}</b> · {r["theme"]} · {r["size"]}<br>{r["description"]}</figcaption></figure>'
        for r in records
    )
    (OUT / "index.html").write_text(
        "<!doctype html><meta charset=utf-8><title>PenguinSpace 0.3.1 UI gallery</title>"
        "<style>body{font:14px/20px 'Segoe UI',sans-serif;margin:24px;background:#f3f3f3}main{display:grid;grid-template-columns:repeat(auto-fill,minmax(360px,1fr));gap:16px}"
        "figure{margin:0;background:#fff;border:1px solid #0000000f;border-radius:8px;padding:8px}img{width:100%;border-radius:4px}figcaption{color:#5c5c5c;font-size:12px;margin-top:6px}</style>"
        f"<h1>PenguinSpace 0.3.1 UI gallery</h1><p>Headless Edge, backend mocked, clock {NOW:%Y-%m-%d %H:%M} UTC. See README.md.</p><main>{cards}</main>",
        encoding="utf-8",
    )
    print(f"{len(records)} shots, {failures} with problems")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
