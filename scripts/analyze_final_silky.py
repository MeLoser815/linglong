#!/usr/bin/env python3
from PIL import Image, ImageDraw
import numpy as np, glob

FRAME_DIR = "/workspace/commission-site-screenshots/v2/frames"
files = sorted(glob.glob(FRAME_DIR + "/f*.png"))
print("n_frames", len(files))

CONTENT=(280,96,1410,870)
CHART=(300,380,980,700)
TITLE=(300,24,560,72)
SIDEBAR=(24,140,240,500)

def load(i):
    return np.asarray(Image.open(files[i]).convert("RGB"), dtype=np.float32)

def crop(a, box):
    x0,y0,x1,y1=box
    return a[y0:y1, x0:x1]

def dark(a, box=CONTENT, thr=230):
    c=crop(a,box)
    return 100*np.any(c<thr,axis=2).mean()

def blue(a):
    c=crop(a,CHART)
    r,g,b=c[:,:,0],c[:,:,1],c[:,:,2]
    return 100*(((b>r+20)&(b>110))|((g>r+15)&(b>r+5)&(g>90))).mean()

def vshift(a,b):
    sa=crop(a,CONTENT)[:,:220,1].mean(1); sb=crop(b,CONTENT)[:,:220,1].mean(1)
    sa-=sa.mean(); sb-=sb.mean()
    best,bs=0,-1e9
    for s in range(-12,13):
        aa,bb=(sa[-s:],sb[:len(sa)+s]) if s<0 else ((sa[:-s],sb[s:]) if s>0 else (sa,sb))
        if len(aa)<40: continue
        sc=float(np.dot(aa,bb)/(np.linalg.norm(aa)*np.linalg.norm(bb)+1e-6))
        if sc>bs: bs,best=sc,s
    return best

def ind_y(a):
    c=crop(a,SIDEBAR)
    r,g,b=c[:,:,0],c[:,:,1],c[:,:,2]
    score=(b-r)+(220-c.mean(2))
    return int(np.argmax(score.mean(1)))

# content jumps
jumps=[]
for i in range(1,len(files)):
    d=float(np.mean(np.abs(crop(load(i),CONTENT)-crop(load(i-1),CONTENT))))
    if d>7: jumps.append((i,round(d,2)))
print("jumps", jumps)

switches=[]
for i,_ in jumps:
    if i>50 and (not switches or i-switches[-1]>18):
        switches.append(i)
print("switches", switches)

blank_post=[]
first=next(i for i in range(len(files)) if dark(load(i))>3)
print("first_content", first)

all_blank=[]
for i in range(first, len(files)):
    d=dark(load(i))
    if d<1.0: all_blank.append((i,round(d,2)))
print("blankish_lt1", all_blank)

for ch in switches:
    print(f"\n=== switch f{ch:04d} ===")
    ys=[]
    shifts=[]
    for i in range(ch-2, min(len(files), ch+12)):
        a=load(i)
        d=dark(a); b=blue(a); luma=crop(a,CONTENT).mean()
        y=ind_y(a)
        if i>ch-2:
            shifts.append(vshift(load(i-1),a))
        ys.append(y)
        print(f"  f{i:04d} dark={d:5.2f} blue={b:5.2f} luma={luma:6.1f} indY={y}")
    print("  vshifts", shifts, "indY_seq", ys)
    # residual: if blue drops from high to low in 1 frame without lingering mid high on non-dash pages
    mid_motion = any(abs(s)>=2 for s in shifts[:6]) or len(set(ys))>1
    print("  has_mid_motion", mid_motion)

# strips
def strip(idxs, name):
    imgs=[]
    for i in idxs:
        im=Image.open(files[i]).convert("RGB").resize((320,200))
        dr=ImageDraw.Draw(im); dr.rectangle([0,0,90,18],fill=(28,36,52)); dr.text((4,3),f"f{i:04d}",fill=(255,255,255))
        imgs.append(im)
    canvas=Image.new("RGB",(320*len(imgs),200),(246,244,240))
    for k,im in enumerate(imgs): canvas.paste(im,(k*320,0))
    canvas.save(f"{FRAME_DIR}/{name}.png"); print("wrote", name)

for n,ch in enumerate(switches[:6]):
    idxs=[ch-1,ch,ch+1,ch+2,ch+3,ch+5,ch+8]
    strip([i for i in idxs if 0<=i<len(files)], f"strip_sw{n+1}")

# go version check
print("\nDONE")
