"""Build Unity asset bundles named like O.N.G.E.K.I. and maimai DX assets,
for testing the static data readers' image extraction against UnityPy.

    /path/to/artemis/.venv/bin/python -I tools/unitydump/make_reader_fixtures.py \
        <small.bundle> [<atlas.bundle>] <outdir>

<small.bundle> is any bundle holding one Texture2D and one Sprite that uses
it; each copy gets a renamed texture/sprite and generated pixels, so no
pixels of the source bundle are kept. <atlas.bundle>, optional, is a bundle
with many Sprites; a few of them are renamed to ui_plate_* to exercise
atlases and textures shared between sprites (its pixels are kept).

Writes <outdir>/ongeki/assets/* and <outdir>/mai2/AssetBundleImages/*.
"""

import os
import random
import sys

import UnityPy
from PIL import Image

RGBA32, RGB24, RGB565, DXT1, DXT5, RGBA4444 = 4, 3, 7, 10, 12, 13


def pattern(seed, w, h):
    rnd = random.Random(seed)
    img = Image.new("RGBA", (w, h))
    px = img.load()
    a, b, c = rnd.randrange(1, 9), rnd.randrange(1, 9), rnd.randrange(256)
    for y in range(h):
        for x in range(w):
            px[x, y] = (
                (x * a + c) & 255,
                (y * b + x) & 255,
                (x ^ y) * 3 & 255,
                255 if (x // 8 + y // 8) % 3 else (x * 5 + y) & 255,
            )
    for _ in range(w * h // 20):
        px[rnd.randrange(w), rnd.randrange(h)] = tuple(rnd.randrange(256) for _ in range(4))
    return img


def variant(src, out, tex_name, sprite_name, seed, size, fmt):
    env = UnityPy.load(src)
    for obj in env.objects:
        if obj.type.name == "Texture2D":
            t = obj.read()
            t.m_Name = tex_name
            t.set_image(pattern(seed, *size), target_format=fmt)
            t.save()
        elif obj.type.name == "Sprite":
            s = obj.read()
            s.m_Name = sprite_name
            s.save()
    with open(out, "wb") as f:
        f.write(env.file.save())


def main(argv):
    src, atlas, outdir = (argv[0], None, argv[1]) if len(argv) == 2 else argv
    og = os.path.join(outdir, "ongeki", "assets")
    mai = os.path.join(outdir, "mai2", "AssetBundleImages")
    os.makedirs(og, exist_ok=True)
    os.makedirs(mai, exist_ok=True)

    # (file name, texture name, format, size); the sprite keeps a dull name
    for i, (f, name, fmt, size) in enumerate(
        [
            ("ui_jacket_000123", "ui_jacket_000123", DXT1, (256, 256)),
            ("ui_jacket_000128", "UI_Jacket_000128", RGB565, (128, 128)),
            ("ui_card_000456", "UI_Card_000456", RGBA32, (96, 128)),
            ("ui_card_000458", "ui_card_000458", DXT5, (64, 64)),
            ("ui_userplate_000789", "ui_userplate_000789", RGB24, (100, 40)),
            ("ui_jacket_000124_s", "ui_jacket_000124_s", RGBA32, (32, 32)),  # file skipped
            ("ui_card_chara_000001", "ui_card_000001", RGBA32, (32, 32)),  # file skipped
            ("ui_jacket_000125", "ui_jacket_abc", RGBA32, (32, 32)),  # invalid id
            ("ui_jacket_000126", "ui_jacket_000126_s", RGBA32, (32, 32)),  # name skipped
            ("ui_cardfoo_000002", "ui_misc_000002", RGBA32, (32, 32)),  # name skipped
            ("other_000003", "ui_jacket_000003", RGBA32, (32, 32)),  # file skipped
        ]
    ):
        variant(src, os.path.join(og, f), name, "sprite", 1000 + i, size, fmt)
    with open(os.path.join(og, "ui_jacket_000127"), "wb") as fh:
        fh.write(b"not a unity file")

    # (file name, sprite name, format)
    for i, (f, name, fmt) in enumerate(
        [
            ("jacket_321", "UI_Jacket_000321", DXT1),
            ("jacket_322_s", "ui_jacket_000322_s", RGBA32),
            ("chara_1", "ui_chara_000001", RGBA32),
            ("chara_1_base", "ui_chara_000001_base", RGBA32),
            ("chara_1_lframe", "UI_Chara_000001_LFrame", RGBA32),
            ("icon_2", "ui_icon_000002", DXT5),
            ("frame_3", "ui_frame_000003", RGB24),
            ("frame_3_s", "ui_frame_000003_s", RGBA32),
            ("plate_4", "UI_Plate_000004", RGBA4444),
            ("other_5", "ui_other_000005", RGBA32),
            ("chara_icon", "ui_chara_000009_s", RGBA32),
        ]
    ):
        variant(src, os.path.join(mai, f), "texture", name, 2000 + i, (64, 64), fmt)

    if atlas:
        env = UnityPy.load(atlas)
        n = 0
        for obj in env.objects:
            if obj.type.name == "Sprite" and n < 5:
                s = obj.read()
                s.m_Name = "ui_plate_%06d" % (100 + n)
                s.save()
                n += 1
        with open(os.path.join(mai, "atlas"), "wb") as fh:
            fh.write(env.file.save())


if __name__ == "__main__":
    main(sys.argv[1:])
