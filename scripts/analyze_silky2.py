#!/usr/bin/env python3
from PIL import Image, ImageDraw, ImageFont
import numpy as np, glob, os

FRAME_DIR = "/workspace/commission-site-screenshots/v2/frames"
files = sorted(glob.glob(FRAME_DIR + "/f*.png"))
print("frames", len(files))

def load(i):
    return np.asarray(Image.open(files[i]).convert("RGB"), dtype=np.float32)

# Regions for 1440x900
SIDEBAR_NAV = (24, 140, 240, 500)  # nav items
CONTENT = (280, 96, 1410, 870)
TITLE = (300, 24, 560, 72)
# dashboard chart blue zone approx
CHART_ZONE = (300, 380, 980, 700)
# table body zone
TABLE_ZONE = (300, 200, 1380, 820)

def crop(a, box):
    x0,y0,x1,y1 = box
    return a[y0:y1, x0:x1]

def dark_pct(a, box, thr=230):
    c = crop(a, box)
    return 100.0 * np.any(c < thr, axis=2).mean()

def blue_pct(a, box):
    c = crop(a, box)
    r,g,b = c[:,:,0], c[:,:,1], c[:,:,2]
    # chart blues/teals typical of dashboard
    m = ((b > r + 20) & (b > 110)) | ((g > r + 15) & (b > r + 5) & (g > 90))
    return 100.0 * m.mean()

def mean_rgb(a, box):
    c = crop(a, box)
    return tuple(c.mean(axis=(0,1)).tolist())

def title_hash(a):
    c = crop(a, TITLE).astype(np.uint8)
    # binary-ish
    return (c.mean(axis=2) < 180).tobytes()

# Find major route changes by title hash + content structure
hashes = [title_hash(load(i)) for i in range(len(files))]
changes = [i for i in range(1, len(files)) if hashes[i] != hashes[i-1]]
# cluster nearby changes
major = []
for c in changes:
    if not major or c - major[-1] > 25:
        major.append(c)
print("clustered_title_changes", major)

# Also detect by content composition jump (mean abs diff)
jumps = []
for i in range(1, len(files)):
    d = float(np.mean(np.abs(crop(load(i), CONTENT) - crop(load(i-1), CONTENT))))
    if d > 8:
        jumps.append((i, d))
print("large_content_jumps", jumps[:20])

# Merge jumps into candidate switches
cands = sorted(set([j for j,_ in jumps if j > 40] + [c for c in major if c > 40]))
# de-dupe within 15 frames
switches = []
for c in cands:
    if not switches or c - switches[-1] > 20:
        switches.append(c)
print("switch_candidates", switches)

def analyze_switch(ch, label):
    print(f"\n######## {label} @ f{ch:04d} ########")
    rows = []
    for i in range(max(0, ch-4), min(len(files), ch+14)):
        a = load(i)
        d = dark_pct(a, CONTENT)
        bp = blue_pct(a, CHART_ZONE)
        tp = dark_pct(a, TITLE, thr=200)
        luma = crop(a, CONTENT).mean()
        # residual score: if title changed to commissions/orders but chart blues still high
        rows.append((i, d, bp, luma, tp))
        print(f"  f{i:04d} contentDark={d:5.2f}% chartBlue={bp:5.2f}% contentLuma={luma:6.1f} titleDark={tp:5.2f}%")
    # Mid-transition: find frames between ch and ch+8 with luma higher than settled and dark lower than settled but still >1
    settled = rows[-1]
    at = next(r for r in rows if r[0] == ch)
    mids = [r for r in rows if ch <= r[0] <= ch+8 and r[3] > settled[3] + 0.3 and r[1] > 1.0]
    print(f"  mid_transition_frames={[r[0] for r in mids]} (higher luma than settled, still has content)")
    # blank check
    blanks = [r[0] for r in rows if r[0] >= ch and r[1] < 1.0]
    print(f"  blankish_after_switch={blanks}")
    # residual: after switch, if going away from dashboard, chartBlue should drop quickly
    return rows

# Identify login->dash as first big jump after frame 50 with rising content
for ch in switches:
    analyze_switch(ch, "switch")

# Build annotated strips for key switches: before, at, +2, +4, +8
def strip(indices, name):
    imgs = []
    for i in indices:
        im = Image.open(files[i]).convert("RGB")
        im = im.resize((360, 225))
        d = ImageDraw.Draw(im)
        d.rectangle([0,0,120,22], fill=(28,36,52))
        d.text((6,4), f"f{i:04d}", fill=(255,255,255))
        imgs.append(im)
    w = sum(im.width for im in imgs)
    canvas = Image.new("RGB", (w, 225), (246,244,240))
    x = 0
    for im in imgs:
        canvas.paste(im, (x, 0)); x += im.width
    path = f"{FRAME_DIR}/{name}.png"
    canvas.save(path)
    print("wrote", path)
    return path

paths = []
for idx, ch in enumerate(switches[:6]):
    idxs = [ch-2, ch-1, ch, ch+1, ch+2, ch+3, ch+5, ch+8]
    idxs = [i for i in idxs if 0 <= i < len(files)]
    paths.append(strip(idxs, f"strip_sw{idx+1}"))

# Sidebar indicator motion: measure highlight band Y by finding primary-tint rows in sidebar
def indicator_y(a):
    c = crop(a, SIDEBAR_NAV)
    # primary/10 tint ~ light blue-gray: higher B relative, not white
    r,g,b = c[:,:,0], c[:,:,1], c[:,:,2]
    # highlight: slightly blue and darker than pure white
    score = (b - r) + (220 - c.mean(axis=2))
    row = score.mean(axis=1)
    # peak region
    return int(np.argmax(row))

print("\n=== sidebar indicator Y across switches ===")
for ch in switches[:6]:
    ys = []
    for i in range(ch-2, min(len(files), ch+12)):
        ys.append((i, indicator_y(load(i))))
    print(f"@{ch}:", ys)
