#!/usr/bin/env python3
from PIL import Image
import numpy as np
import os, glob

FRAME_DIR = "/workspace/commission-site-screenshots/v2/frames"
files = sorted(glob.glob(FRAME_DIR + "/f*.png"))
print("n_frames", len(files), "fps_extract", 40)

# Crop regions (1440x900)
# title area in header
TITLE = (720, 28, 1100, 70)  # approx title text region in main header
# main content (exclude sidebar ~256px and header ~80px)
CONTENT = (280, 100, 1400, 860)
# chart area on dashboard (lower mid)
CHART = (300, 360, 1000, 700)
# sidebar nav highlight area
SIDEBAR = (16, 120, 250, 520)

def load(path):
    return np.asarray(Image.open(path).convert("RGB"), dtype=np.float32)

def crop(arr, box):
    x0,y0,x1,y1 = box
    return arr[y0:y1, x0:x1]

def content_dark_pct(arr):
    c = crop(arr, CONTENT)
    # pixels meaningfully darker than near-white background
    dark = np.any(c < 235, axis=2)
    return 100.0 * dark.mean()

def mean_lum(arr, box):
    c = crop(arr, box)
    return c.mean()

def title_sig(arr):
    c = crop(arr, TITLE)
    # coarse signature: downsample
    small = c[::4, ::4].astype(np.int16)
    return small.tobytes()

def content_shift(a, b):
    # estimate vertical shift via correlation on a mid strip
    ca = crop(a, CONTENT)[:, :, 1]  # G channel
    cb = crop(b, CONTENT)[:, :, 1]
    # use left portion of content
    strip_a = ca[:, :200].mean(axis=1)
    strip_b = cb[:, :200].mean(axis=1)
    # normalize
    strip_a = strip_a - strip_a.mean()
    strip_b = strip_b - strip_b.mean()
    best, best_s = 0, -1e18
    for s in range(-16, 17):
        if s < 0:
            aa, bb = strip_a[-s:], strip_b[:len(strip_a)+s]
        elif s > 0:
            aa, bb = strip_a[:-s], strip_b[s:]
        else:
            aa, bb = strip_a, strip_b
        if len(aa) < 50: continue
        score = float(np.dot(aa, bb) / (np.linalg.norm(aa)*np.linalg.norm(bb)+1e-6))
        if score > best_s:
            best_s, best = score, s
    return best, best_s

def chart_color_pct(arr):
    c = crop(arr, CHART)
    # blue-ish or teal pixels (chart lines/areas)
    r,g,b = c[:,:,0], c[:,:,1], c[:,:,2]
    blue = (b > r + 15) & (b > 100) & (g < b + 40)
    teal = (g > r + 10) & (g > 80) & (b > r)
    return 100.0 * (blue | teal).mean()

def sidebar_contrast(arr):
    c = crop(arr, SIDEBAR)
    # darkest 5% mean vs median
    flat = c.mean(axis=2).ravel()
    flat.sort()
    dark = flat[: max(1, len(flat)//20)].mean()
    return float(dark)

# Detect title changes
sigs = []
changes = []
prev = None
for i, f in enumerate(files):
    arr = load(f)
    sig = title_sig(arr)
    sigs.append(sig)
    if prev is not None and sig != prev:
        changes.append(i)
    prev = sig

print("title_change_frames", changes)

# Analyze each change window: -2 .. +12 frames (~0.35s at 40fps)
results = []
blankish = []
for ci, ch in enumerate(changes):
    window = list(range(max(0, ch-3), min(len(files), ch+14)))
    print(f"\n=== switch@{ch} ({files[ch]}) ===")
    for i in window:
        arr = load(files[i])
        dark = content_dark_pct(arr)
        chart = chart_color_pct(arr)
        side = sidebar_contrast(arr)
        if i > 0:
            shift, sc = content_shift(load(files[i-1]), arr)
        else:
            shift, sc = 0, 0
        # mid-transition heuristic: content dark ok but opacity/luma higher than settled
        luma = mean_lum(arr, CONTENT)
        flag = ""
        if dark < 0.9:
            flag = "BLANKISH"
            blankish.append(i)
        print(f"  f{i:04d} dark={dark:5.2f}% luma={luma:6.1f} chart={chart:5.2f}% sideDark={side:5.1f} vshift={shift:+d} {flag}")
    results.append(ch)

# Global blankish after first real content
first_content = next((i for i,f in enumerate(files) if content_dark_pct(load(f)) > 2.0), 0)
print("\nfirst_content_frame", first_content)
post = []
for i in range(first_content, len(files)):
    d = content_dark_pct(load(files[i]))
    if d < 0.9:
        post.append((i, d))
print("post_login_blankish_count", len(post), post[:10])

# Detect mid-transition: around each switch, look for frames where luma is between start and end
print("\n=== mid-transition evidence ===")
for ch in changes:
    if ch < 5: 
        print(f"skip early noise @{ch}")
        continue
    before = load(files[max(0, ch-2)])
    at = load(files[ch])
    after = load(files[min(len(files)-1, ch+10)])
    lb, la, lf = mean_lum(before, CONTENT), mean_lum(at, CONTENT), mean_lum(after, CONTENT)
    db, da, df = content_dark_pct(before), content_dark_pct(at), content_dark_pct(after)
    # compare consecutive diffs in first 8 frames after switch
    diffs = []
    for j in range(ch, min(len(files)-1, ch+10)):
        a1 = crop(load(files[j]), CONTENT)
        a2 = crop(load(files[j+1]), CONTENT)
        diffs.append(float(np.mean(np.abs(a1-a2))))
    print(f"switch@{ch}: luma before/at/settled={lb:.1f}/{la:.1f}/{lf:.1f} dark={db:.2f}/{da:.2f}/{df:.2f} mean_abs_diff_next10={np.mean(diffs):.2f} max={max(diffs):.2f}")
    # vertical positions should move a few px then settle (page-rise 7px)
    shifts = []
    for j in range(ch, min(len(files)-1, ch+8)):
        s,_ = content_shift(load(files[j]), load(files[j+1]))
        shifts.append(s)
    print(f"  successive_vshifts={shifts}")

# Build contact sheets for visual check
def sheet(indices, name, cols=5):
    imgs = [Image.open(files[i]).resize((288,180)) for i in indices if 0 <= i < len(files)]
    if not imgs: return
    cols = min(cols, len(imgs))
    rows = (len(imgs)+cols-1)//cols
    canvas = Image.new("RGB", (cols*288, rows*180), (246,244,240))
    for k,im in enumerate(imgs):
        canvas.paste(im, ((k%cols)*288, (k//cols)*180))
    out = f"{FRAME_DIR}/{name}.png"
    canvas.save(out)
    print("wrote", out)

# login->dash: find first change after frame 80
real = [c for c in changes if c >= 80]
if real:
    ch0 = real[0]
    sheet(list(range(ch0-2, ch0+12)), "sheet_login")
    for i, ch in enumerate(real[:6]):
        sheet(list(range(ch-2, ch+12)), f"sheet_sw{i+1}")
print("done")
