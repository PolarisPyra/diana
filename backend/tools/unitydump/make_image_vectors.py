"""Generate internal/unity/testdata/image_vectors.json.gz.

Seeded random cases for the parts of the image code the real-data runs do
not reach (or reach only lightly), with the results Pillow 11 and UnityPy
1.23 give. internal/unity/vectors_test.go checks the Go port against them.

    /path/to/artemis/.venv/bin/python -I tools/unitydump/make_image_vectors.py internal/unity/testdata/image_vectors.json.gz
"""

import gzip
import hashlib
import json
import random
import struct
import sys
from types import SimpleNamespace

from PIL import Image, ImageDraw
from PIL.Image import Transform, Transpose
from UnityPy.classes.generated import AABB, ChannelInfo, SpriteRenderData, SubMesh, Vector3f, VertexData
from UnityPy.export import SpriteHelper
from UnityPy.export.Texture2DConverter import parse_image_data
from UnityPy.helpers.MeshHelper import MeshHandler

R = random.Random(20261208)
MODES = ["RGBA", "RGB", "L", "LA"]


def f32(x):
    return struct.unpack("<f", struct.pack("<f", x))[0]


def rand_image(mode=None, w=None, h=None):
    mode = mode or R.choice(MODES[:3])
    w = R.randint(1, 12) if w is None else w
    h = R.randint(1, 12) if h is None else h
    data = bytes(R.getrandbits(8) for _ in range(w * h * len(mode)))
    return Image.frombytes(mode, (w, h), data)


def enc_image(img):
    return {"mode": img.mode, "w": img.width, "h": img.height, "pix": img.tobytes().hex()}


def result(img):
    return {"mode": img.mode, "size": list(img.size), "sha1": hashlib.sha1(img.convert("RGBA").tobytes()).hexdigest()}


def run(fn):
    try:
        return fn()
    except Exception as e:  # noqa: BLE001
        return {"error": "%s: %s" % (type(e).__name__, e)}


def fhex(v):
    if v != v:
        return "nan"
    return struct.pack("<d", float(v)).hex()


def coord(lo, hi):
    k = R.random()
    if k < 0.4:
        return R.randint(lo, hi)
    if k < 0.6:
        return R.randint(lo, hi) + 0.5
    return R.uniform(lo, hi)


cases = []

# ImageDraw.polygon on a mode "1" image
for _ in range(500):
    w, h = R.randint(1, 24), R.randint(1, 24)
    n = 3 if R.random() < 0.8 else R.randint(3, 7)
    if R.random() < 0.1:
        p = (coord(-3, w + 3), coord(-3, h + 3))
        pts = [p] * n
    elif R.random() < 0.1:
        pts = [(coord(-3, w + 3), coord(-3, h + 3))]
        pts.append((pts[0][0] + R.randint(-5, 5), pts[0][1]))
        pts.append((pts[0][0] + R.randint(-5, 5), pts[0][1] + R.choice([0, 0, 1])))
    else:
        pts = [(coord(-3, w + 3), coord(-3, h + 3)) for _ in range(n)]
    ink = R.choice([1, 255])
    mask = Image.new("1", (w, h))
    ImageDraw.Draw(mask).polygon(pts, fill=ink)
    cases.append({"kind": "polygon", "w": w, "h": h, "pts": [list(p) for p in pts], "ink": ink,
                  "want": hashlib.sha1(mask.convert("L").tobytes()).hexdigest()})

# Image.transform(size, AFFINE, A) with the defaults copy_triangle uses
for _ in range(300):
    src = rand_image()
    size = (R.randint(1, 14), R.randint(1, 14))
    k = R.random()
    if k < 0.25:
        a = [R.uniform(-2, 2), 0.0, R.uniform(-4, 14), 0.0, R.uniform(-2, 2), R.uniform(-4, 14)]
    elif k < 0.5:
        a = [R.choice([-1, 0.5, 1, 2]) * 1.0 for _ in range(6)]
        a[2], a[5] = R.randint(-4, 12) + R.choice([0, 0.5]), R.randint(-4, 12) + R.choice([0, 0.25])
    elif k < 0.9:
        a = [R.uniform(-3, 3), R.uniform(-3, 3), R.uniform(-10, 20), R.uniform(-3, 3), R.uniform(-3, 3), R.uniform(-10, 20)]
    else:
        a = [R.uniform(-1e6, 1e6) for _ in range(6)]
    cases.append({"kind": "affine", "src": enc_image(src), "size": list(size), "a": [fhex(x) for x in a],
                  "want": run(lambda: result(src.transform(size, Transform.AFFINE, a)))})


def rand_tri(lo, hi):
    return [(R.randint(lo, hi), R.randint(lo, hi)) for _ in range(3)]


# linalg_solve, as copy_triangle calls it
for _ in range(300):
    big = R.choice([16, 300, 4096])
    st, dt = rand_tri(0, big), rand_tri(0, big)
    if R.random() < 0.05:
        dt[2] = dt[1]
    ((x11, x12), (x21, x22), (x31, x32)) = st
    ((y11, y12), (y21, y22), (y31, y32)) = dt
    M = [[y11, y12, 1, 0, 0, 0], [y21, y22, 1, 0, 0, 0], [y31, y32, 1, 0, 0, 0],
         [0, 0, 0, y11, y12, 1], [0, 0, 0, y21, y22, 1], [0, 0, 0, y31, y32, 1]]
    y = [x11, x21, x31, x12, x22, x32]
    got = run(lambda: SpriteHelper.linalg_solve(M, y))
    cases.append({"kind": "linalg", "st": st, "dt": dt,
                  "want": got if isinstance(got, dict) else [fhex(v) for v in got]})

# copy_triangle
for _ in range(300):
    mode = R.choice(MODES[:3])
    src = rand_image(mode, R.randint(1, 16), R.randint(1, 16))
    dst = rand_image(mode, R.randint(1, 16), R.randint(1, 16))
    st = rand_tri(-2, 17)
    if R.random() < 0.4:
        off = (R.randint(-3, 3), R.randint(-3, 3))
        dt = [(x + off[0], y + off[1]) for x, y in st]
    else:
        dt = rand_tri(-2, 17)
    before = enc_image(dst)

    def ct():
        SpriteHelper.copy_triangle(src, tuple(st), dst, tuple(dt))
        return result(dst)

    cases.append({"kind": "copytri", "src": enc_image(src), "dst": before, "st": st, "dt": dt, "want": run(ct)})


def rand_mesh(nv):
    zc = f32(R.uniform(-1, 1))
    k = R.random()
    verts = []
    for _ in range(nv):
        x, y = f32(R.uniform(-2, 2)), f32(R.uniform(-2, 2))
        if k < 0.7:
            verts.append((x, y, zc))
        elif k < 0.85:
            verts.append((zc, x, y))
        else:
            verts.append((x, y, f32(R.uniform(-1, 1))))
    return verts


# render_sprite_mesh: random meshes (mostly degenerate somewhere, so they
# end in ZeroDivisionError as in UnityPy), meshes of distinct triangles, and
# meshes whose UVs match the positions so copy_triangle takes its copy path
for n in range(400):
    nv = R.randint(3, 8)
    verts = rand_mesh(nv)
    tex = rand_image(R.choice(["RGBA", "RGB", "L"]), R.randint(4, 40), R.randint(4, 40))
    if n < 100:
        uv = [(f32(R.random()), f32(R.random())) for _ in range(nv)]
        tris = [tuple(R.randrange(nv) for _ in range(3)) for _ in range(R.randint(1, 5))]
        ptu = R.choice([1.0, 2.0, 3.0, f32(R.uniform(1, 6))])
    else:
        tris = [tuple(R.sample(range(nv), 3)) for _ in range(R.randint(1, 5))]
        ptu = R.choice([8.0, 10.0, f32(R.uniform(4, 12))])
        if n < 250:
            uv = [(f32(R.random()), f32(R.random())) for _ in range(nv)]
        else:
            # positions on whole pixels and UVs at the same pixel offsets
            ptu = 1.0
            verts = [(float(R.randint(0, 20)), float(R.randint(0, 20)), 0.0) for _ in range(nv)]
            ox, oy = R.randint(0, 10), R.randint(0, 10)
            mx, my = min(v[0] for v in verts), min(v[1] for v in verts)
            uv = [((v[0] - mx + ox) / tex.width, (v[1] - my + oy) / tex.height) for v in verts]
    mesh = SimpleNamespace(m_Vertices=verts, m_UV0=uv, get_triangles=lambda tris=tris: [tris])
    sprite = SimpleNamespace(m_PixelsToUnits=ptu)
    cases.append({"kind": "render", "tex": enc_image(tex), "verts": [[fhex(c) for c in v] for v in verts],
                  "uv": [[fhex(c) for c in t] for t in uv], "tris": tris, "ptu": fhex(ptu),
                  "want": run(lambda: result(SpriteHelper.render_sprite_mesh(sprite, mesh, tex)))})

# mask_sprite
for _ in range(200):
    nv = R.randint(3, 8)
    verts = rand_mesh(nv)
    subs = [[tuple(R.randrange(nv) for _ in range(3)) for _ in range(R.randint(1, 4))] for _ in range(R.randint(1, 2))]
    ptu = R.choice([1.0, 3.0, f32(R.uniform(1, 6))])
    img = rand_image(R.choice(MODES), R.randint(1, 16), R.randint(1, 16))
    before = enc_image(img)
    mesh = SimpleNamespace(m_Vertices=verts, get_triangles=lambda subs=subs: subs)
    sprite = SimpleNamespace(m_PixelsToUnits=ptu)
    cases.append({"kind": "mask", "img": before, "verts": [[fhex(c) for c in v] for v in verts], "subs": subs,
                  "ptu": fhex(ptu), "want": run(lambda: result(SpriteHelper.mask_sprite(sprite, mesh, img)))})

# transposes and crops as get_image_from_sprite uses them
for op in ["FLIP_LEFT_RIGHT", "FLIP_TOP_BOTTOM", "ROTATE_180", "ROTATE_270"] * 10:
    img = rand_image(R.choice(MODES))
    cases.append({"kind": "transpose", "img": enc_image(img), "op": op,
                  "want": result(img.transpose(getattr(Transpose, op)))})
for _ in range(150):
    img = rand_image(R.choice(MODES))
    box = [coord(-4, 16) for _ in range(4)]
    if R.random() < 0.7:
        box[2], box[3] = box[0] + abs(coord(0, 10)), box[1] + abs(coord(0, 10))
    cases.append({"kind": "crop", "img": enc_image(img), "box": [fhex(v) for v in box],
                  "want": run(lambda: result(img.crop(box)))})

# Image.merge("RGBA", (*orig.split()[:3], alpha.split()[0]))
for _ in range(60):
    w, h = R.randint(1, 8), R.randint(1, 8)
    orig = rand_image(R.choice(["RGBA", "RGB", "L"]), w, h)
    alpha = rand_image(R.choice(["RGBA", "RGB", "L"]), w, h) if R.random() < 0.85 else rand_image()
    cases.append({"kind": "merge", "img": enc_image(orig), "alpha": enc_image(alpha),
                  "want": run(lambda: result(Image.merge("RGBA", (*orig.split()[:3], alpha.split()[0]))))})

# MeshHandler on sprite render data
TABLES = {2019: "feBbHhBbHhIi", 2018: "feBBbHhBbHhIi", 2017: "feBBbHhBbHhIi", 5: "feBBI"}
for _ in range(200):
    major = R.choice([2019, 2019, 2018, 2017, 5])
    version = (major, R.randint(0, 4), R.randint(0, 9), 0)
    nch = 14 if major >= 2018 else 8
    count = R.randint(0, 6)
    channels = []
    for i in range(nch):
        if R.random() < 0.4 or i in (0, 3 if major < 2018 else 4):
            fmt = R.randrange(len(TABLES[major])) if R.random() < 0.5 else 0
            channels.append(ChannelInfo(stream=R.choice([0, 0, 1]), offset=0, format=fmt, dimension=R.choice([2, 3, 4, 2 | 0x10])))
        else:
            channels.append(ChannelInfo(stream=0, offset=0, format=0, dimension=0))
    # offsets within each stream, as Unity lays them out
    for s in (0, 1):
        off = 0
        for c in channels:
            if c.stream == s and c.dimension:
                c.offset = off
                off += (c.dimension & 0xF) * struct.calcsize(TABLES[major][c.format])
    need = 0
    for s in (0, 1):
        stride = sum((c.dimension & 0xF) * struct.calcsize(TABLES[major][c.format]) for c in channels if c.stream == s and c.dimension)
        need = (need + count * stride + 15) & ~15
    dlen = need if R.random() < 0.9 else max(0, need - R.randint(1, 8))
    data = bytes(R.getrandbits(8) for _ in range(dlen))
    nidx = R.randint(0, 14)
    ib = bytes(R.getrandbits(8) % max(count, 1) if i % 2 == 0 else 0 for i in range(nidx * 2))
    if R.random() < 0.05:
        ib = ib + b"\x00"
    subs = []
    for _ in range(R.randint(0, 2)):
        subs.append((R.randrange(0, 12, 2) if R.random() < 0.9 else R.randrange(1, 12, 2), R.randint(0, 12), R.choice([0, 0, 1, 2, 3])))
    aabb = AABB(m_Center=Vector3f(0, 0, 0), m_Extent=Vector3f(0, 0, 0))
    rd = SpriteRenderData(
        settingsRaw=0, texture=None, textureRect=None, textureRectOffset=None,
        m_IndexBuffer=list(ib), m_SubMeshes=[SubMesh(firstByte=a, firstVertex=0, indexCount=b, localAABB=aabb, vertexCount=0, topology=t) for a, b, t in subs],
        m_VertexData=VertexData(m_DataSize=data, m_VertexCount=count, m_Channels=channels),
    )

    def mesh_result():
        m = MeshHandler(rd, version)
        m.process()
        out = {
            "vertices": None if m.m_Vertices is None else [[fhex(c) for c in v] for v in m.m_Vertices],
            "uv0": None if m.m_UV0 is None else [[fhex(c) for c in v] for v in m.m_UV0],
        }
        out["triangles"] = run(lambda: [[list(t) for t in s] for s in m.get_triangles()])
        return out

    cases.append({"kind": "mesh", "version": list(version), "count": count,
                  "channels": [[c.stream, c.offset, c.format, c.dimension] for c in channels],
                  "data": data.hex(), "index": ib.hex(), "subs": subs, "want": run(mesh_result)})

# every half float, as struct "e" reads it
halves = b"".join(struct.pack("<d", 0.0 if v != v else v) + (b"n" if v != v else b"") for v in
                  (struct.unpack("<e", struct.pack("<H", i))[0] for i in range(65536)))
cases.append({"kind": "halves", "want": hashlib.sha1(halves).hexdigest()})

# parse_image_data for each supported texture format
FORMATS = {1: 1, 2: 2, 3: 3, 4: 4, 5: 4, 7: 2, 8: 3, 13: 2, 14: 4, 63: 1, 10: -8, 11: -16, 12: -16, 25: -16, 26: -8, 27: -16}
for _ in range(400):
    fmt = R.choice(list(FORMATS))
    w, h = R.randint(1, 13), R.randint(1, 13)
    if R.random() < 0.03:
        w = 0
    bpp = FORMATS[fmt]
    n = w * h * bpp if bpp > 0 else ((w + 3) // 4) * ((h + 3) // 4) * -bpp
    k = R.random()
    if k < 0.05:
        n = max(0, n - R.randint(1, 4))
    elif k < 0.1:
        n += R.randint(1, 9)
    data = bytes(R.getrandbits(8) for _ in range(n))
    cases.append({"kind": "raw", "format": fmt, "w": w, "h": h, "data": data.hex(),
                  "want": run(lambda: result(parse_image_data(data, w, h, fmt, (2019, 4, 0, 0), 0, None, True)))})

with gzip.open(sys.argv[1], "wt") as f:
    json.dump({"pillow": Image.__version__, "cases": cases}, f, separators=(",", ":"))
print(len(cases), "cases;", sum(1 for c in cases if isinstance(c["want"], dict) and "error" in c["want"]), "errors")
