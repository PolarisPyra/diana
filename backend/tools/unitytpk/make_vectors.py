"""Write test vectors for the Go LZMA decoder (internal/unity/testdata).

    /path/to/artemis/.venv/bin/python -I tools/unitytpk/make_vectors.py internal/unity/testdata/lzma_vectors.txt
"""

import lzma
import random
import struct
import sys

from UnityPy.helpers.CompressionHelper import compress_lzma, decompress_lzma


def samples(rng):
    yield b""
    yield b"a"
    yield b"abc" * 1000
    yield bytes(range(256)) * 40
    yield bytes(rng.getrandbits(8) for _ in range(2000))
    words = [b"Texture2D", b"m_Name", b"ui_jacket_", b"\x00\x00\x00\x01", b"Sprite", b"m_RD"]
    for n in (10, 100, 1000, 3000):
        yield b"".join(rng.choice(words) for _ in range(n))
    for n in (300, 4000):
        yield bytes(rng.choice(b"\x00\x01\x02\xff") for _ in range(n))


def main(dst):
    rng = random.Random(1234)
    lines = []
    for data in samples(rng):
        comp = compress_lzma(data)
        assert decompress_lzma(comp) == data
        lines.append(comp.hex() + " " + (data.hex() or "-"))
    # other lc/lp/pb settings, in case a bundle was not written by Unity's defaults
    data = b"".join(rng.choice([b"abc", b"\x00\x10", b"xyzzy", b"q"]) for _ in range(800))
    for lc, lp, pb in ((0, 0, 0), (4, 0, 0), (0, 2, 1), (1, 1, 4), (8, 4, 4)):
        if lc + lp > 4:
            continue
        flt = {"id": lzma.FILTER_LZMA1, "dict_size": 1 << 16, "lc": lc, "lp": lp, "pb": pb}
        c = lzma.LZMACompressor(format=lzma.FORMAT_RAW, filters=[flt])
        raw = c.compress(data) + c.flush()
        props = (pb * 5 + lp) * 9 + lc
        lines.append((bytes([props]) + struct.pack("<I", 1 << 16) + raw).hex() + " " + data.hex())
    with open(dst, "w") as f:
        f.write("\n".join(lines) + "\n")


if __name__ == "__main__":
    main(sys.argv[1])
