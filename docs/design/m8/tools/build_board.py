"""Build the frontdoor design board for M8 in docs/design/m8/ (index.html, board.json, board-data.js).

Uses the board code of the frontdoor-core skill (FRONTDOOR_CORE, default ~/.kiro/skills/frontdoor-core),
but writes the board into this folder instead of .frontdoor/, because the owner asked for it to be
committed. Images are the renders in ../shots/. Rerunning rebuilds the board from scratch; recorded
choices are kept by reading the previous board.json first.
Run: uvx python docs/design/m8/tools/build_board.py
"""
import json
import os
import shutil
import sys
from pathlib import Path

CORE = Path(os.environ.get("FRONTDOOR_CORE", Path.home() / ".kiro" / "skills" / "frontdoor-core"))
sys.path.insert(0, str(CORE / "scripts"))
from fdlib.board import Board  # noqa: E402

BOARD = Path(__file__).resolve().parent.parent

SIZES = [("1440-100", "1440 100%"), ("1440-115", "1440 115%"), ("1008-100", "1008 compact")]


def shots(name, caption):
    return [{"label": f"{s} · {caption}", "light": f"../../../shots/{name}-{k}-light.webp", "dark": f"../../../shots/{name}-{k}-dark.webp"} for k, s in SIZES]


def v(title, concept, strengths, risks, flaws, items):
    imgs = []
    for name, caption in items:
        imgs += shots(name, caption)
    return {"title": title, "concept": concept, "strengths": strengths, "risks": risks, "flaws": flaws, "images": imgs}


PAGES = [
    ("navigation", "Navigation", [
        ("Choice 1: navigation style", "Same Home page in three navigation styles. Pick one.", [
            v("Pane with labels (NavigationView Left)", "Windows 11 Settings style: 280 px pane with icon and label, Settings pinned at the bottom, accent pill on the selected item. Collapses to a 48 px icon rail below 1100 px.",
              "What Windows users know from Settings and File Explorer; labels always visible; scales to more pages.", "Takes 280 px at full width.", "The hamburger button does nothing useful at full width in the sketch.",
              [("home-a", "Pane")]),
            v("Rail with labels under icons", "Microsoft Store and Media Player style: 76 px rail, 20 px icons with a caption under each.",
              "More room for the content; still labelled.", "Long labels (Containers & WSL, Developer tools) wrap to two lines.", "Labels at 11 px are below the type ramp.",
              [("nav-rail", "Rail")]),
            v("Top navigation", "NavigationView Top: page links under the title bar, Settings on the right.",
              "Full width for tables.", "Rare in Windows 11 utility apps; does not scale past six pages; no collapsed state.", "Selected underline is easy to miss.",
              [("nav-top", "Top")]),
        ]),
    ]),
    ("home", "Home", [
        ("Choice 2: Home layout", "Home should show status and one next action. Pick one.", [
            v("One action first", "A hero card with the cache total and one accent button (Review caches, or Scan caches on first run), three small status tiles, then the largest items.",
              "Fixes the empty Home of today: first run offers Scan caches instead of empty boxes.", "Only the cache total gets a large number.", "Largest mixes a WSL disk with caches; the bar scale is set by the WSL disk.",
              [("home-a", "Typical"), ("home-a-first-run", "First run")]),
            v("Four tiles", "Keeps today's metric row with short labels (Found, Safe to clean, WSL disks, Freed this month) and two lists: Largest and Ready to clean.",
              "Closest to today's Home; numbers at a glance.", "Four equal numbers compete; the next action sits in the second list.", "Needs its own first-run state.",
              [("home-b", "Typical")]),
        ]),
    ]),
    ("developer-tools", "Developer tools", [
        ("Choice 3: cache list", "The M7 multi-select list. Grouped by recovery cost, or one flat list sorted by size.", [
            v("Grouped by recovery cost", "Groups: Downloads again, Rebuilds on the next build, Recreated right away, Size only. Risk badge per row; in-use note under the row; sticky footer with the total and the one accent action.",
              "The group tells what the user pays to get the space back; matches the M7 proposal.", "Big caches sit inside groups, so the largest is not always on top.", "The header checkbox selects every selectable row across groups.",
              [("dev-grouped", "5 selected, uv in use"), ("dev-grouped-details", "npm row details open")]),
            v("Flat, sorted by size, with filter chips", "One list sorted by size with a Recovery column and chips All, Safe, Review, Size only, In use.",
              "Largest first; chips answer 'show me only Safe'.", "Recovery cost is one more column to read; compact width gets tight.", "Size-only and not-found rows are folded into the footer link.",
              [("dev-flat", "5 selected")]),
        ]),
        ("Choice 5: review step", "Where the user confirms the selection.", [
            v("ContentDialog", "A dialog lists exactly the selected caches with badge and estimate; primary button names the action and count.",
              "Windows pattern for a destructive confirm; the list stays visible behind.", "A long selection scrolls inside the dialog.", "Danger confirmation checkbox not shown (no real provider is Danger today).",
              [("dev-review-dialog", "Dialog")]),
            v("Review page", "A breadcrumb page (Developer tools > Review) with one consequence line per cache and the action in the footer.",
              "Room for consequence text and warnings.", "One more navigation step; Back must restore the selection.", "",
              [("dev-review-page", "Page")]),
        ]),
        ("Flow and states", "No choice needed: first run, scanning, cleaning, results, scan error.", [
            v("Flow", "The states the panel passes through.", "", "", "Cleaning has no Cancel because the backend has none.",
              [("dev-first-run", "First run"), ("dev-scanning", "Scanning"), ("dev-cleaning", "Cleaning"), ("dev-results", "Results"), ("dev-scan-error", "Scan error")]),
        ]),
    ]),
    ("containers", "Containers & WSL", [
        ("Containers & WSL", "No choice needed. Read-only page with one action, shortened to one line per block.", [
            v("Containers & WSL", "Docker status row, four Docker totals, Compose projects as an expandable list, WSL disks as a list; one footnote instead of a paragraph per card.",
              "About a third of today's height; tags like READ-ONLY are gone.", "Docker sizes are Docker's own numbers; the label says so once.", "",
              [("containers", "Typical"), ("containers-docker-off", "Docker not running"), ("containers-network-dialog", "Remove network")]),
        ]),
    ]),
    ("projects", "Projects", [
        ("Choice 6: projects layout", "List and detail side by side, or a list that opens a detail page.", [
            v("List and detail", "Project list on the left (340 px), detail on the right with Measure, total and generated folders.",
              "Measure result shows next to the button; no scrolling to find it.", "Detail column is narrow at 1008 px.", "",
              [("projects-a", "Measured"), ("projects-measuring", "Measuring"), ("projects-removal-blocked", "Removal blocked, file in use")]),
            v("Table, then detail page", "A full-width table of projects; a row opens Projects > web-shop.",
              "Table sorts and scales to many projects.", "One more click; no comparison between projects while in detail.", "",
              [("projects-b-list", "List"), ("projects-b-detail", "Detail")]),
        ]),
    ]),
    ("history", "History", [
        ("History", "No choice needed. Columns are what, date, freed.", [
            v("History", "Totals, a three-column table, one honest footnote on freed vs drive free space.", "", "", "",
              [("history", "Filled"), ("history-empty", "Empty"), ("history-error", "Error with Details")]),
        ]),
    ]),
    ("settings", "Settings", [
        ("Settings", "No choice needed beyond README choices 8 and 9. Windows 11 Settings rows, saved on change.", [
            v("Settings", "Grouped setting rows with the control on the right; error shown at the field.", "", "", "Diagnostics are not shown (choice 9).",
              [("settings", "Typical"), ("settings-root-error", "Folder rejected")]),
        ]),
    ]),
    ("backdrop", "Mica and solid", [
        ("Mica vs solid fallback", "Decided: Mica with a solid fallback. Shown so the owner can judge both. The Mica tint here is simulated; on Windows it comes from the wallpaper.", [
            v("Mica", "Window and pane transparent; content layer at 50 % white (light) or 30 % grey (dark).", "Native Windows 11 look.", "Tint depends on the wallpaper; contrast checked against an assumed tint range.", "",
              [("home-mica", "Mica (simulated)")]),
            v("Solid fallback", "Opaque #f3f3f3 / #202020 window, #f9f9f9 / #272727 layer, white / #2d2d2d cards.", "Same on Windows 10 and when transparency is off.", "", "",
              [("home-a", "Solid")]),
        ]),
    ]),
    ("accent", "Accent colour", [
        ("Choice 4: accent", "PenguinSpace glacier teal, or the Windows default blue (and later the user's Windows accent).", [
            v("PenguinSpace teal", "Keeps the existing brand hue, deepened for contrast (#0b6e63 light, #4fd1bc dark).", "Recognisable; continues today's app.", "Not the user's accent.", "",
              [("dev-grouped", "Teal")]),
            v("Windows accent", "#005fb8 light, #60cdff dark: the Windows 11 default; the code step could read the user's accent.", "Looks native.", "Reading the system accent needs a backend call; contrast must be rechecked per accent.", "",
              [("dev-system-accent", "Windows blue")]),
        ]),
    ]),
    ("states", "Empty, loading and error", [
        ("Empty, loading, error and in-use states", "No choice needed. Every error is a sentence, a Retry and a Details disclosure with the raw error.", [
            v("States", "Collected from the pages.", "", "", "",
              [("home-starting", "First paint, follows Windows theme"), ("dev-first-run", "Empty: not scanned"), ("dev-scanning", "Loading: scanning"),
               ("dev-scan-error", "Error: scan failed"), ("dev-grouped", "In-use blocked row"), ("containers-docker-off", "Caution: Docker not running"),
               ("projects-no-root", "Empty: no projects folder"), ("projects-removal-blocked", "Error: file in use"), ("history-empty", "Empty: no cleanups"),
               ("history-error", "Error: database locked"), ("settings-root-error", "Error at the field")]),
        ]),
    ]),
    ("foundation", "Icons", [
        ("Icon set", "32 own icons, 20 px and 16 px, 1.5 px stroke, currentColor.", [
            {"title": "Icon sheet", "concept": "Each cell: 20 px, 16 px, 20 px in accent.", "strengths": "", "risks": "16 px icons are scaled from the 20 px drawing and snapped; tune by hand if one blurs.", "flaws": "",
             "images": [{"label": "icons/sheet.html", "light": "../../../shots/icons-sheet-light.webp", "dark": "../../../shots/icons-sheet-dark.webp"}]},
        ]),
    ]),
]


def main():
    old = {}
    if (BOARD / "board.json").exists():
        data = json.loads((BOARD / "board.json").read_text(encoding="utf-8"))
        for p in data["pages"]:
            for r in p["rounds"]:
                old[(p["slug"], r["n"])] = r.get("choice")
        (BOARD / "board.json").unlink()
    for slug, _, _ in PAGES:
        shutil.rmtree(BOARD / slug, ignore_errors=True)
    board = Board(BOARD, project="PenguinSpaceStudio")
    for slug, title, rounds in PAGES:
        board.add_page(slug, title)
        for rtitle, note, variants in rounds:
            rnd, folder = board.new_round(slug, len(variants), rtitle, note)
            for sub in folder.iterdir():
                if sub.is_dir():
                    sub.rmdir()
            spec = {"title": rtitle, "note": note, "compare": False,
                    "variants": [dict(id=chr(65 + i), **var) for i, var in enumerate(variants)]}
            (folder / "round.json").write_text(json.dumps(spec, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
            board.publish_round(slug, rnd["n"])
            if old.get((slug, rnd["n"])):
                rnd["choice"] = old[(slug, rnd["n"])]
    board.save()
    print("board:", (BOARD / "index.html").relative_to(BOARD.parent.parent.parent))


if __name__ == "__main__":
    main()
