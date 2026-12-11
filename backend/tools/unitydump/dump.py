"""UnityPy side of tools/unitydump: print the same JSON lines as the Go tool.

    /path/to/artemis/.venv/bin/python -I tools/unitydump/dump.py objects <file-or-dir>
    /path/to/artemis/.venv/bin/python -I tools/unitydump/dump.py images <file-or-dir>
    /path/to/artemis/.venv/bin/python -I tools/unitydump/dump.py rawdecode <cases.jsonl>
"""

import hashlib
import json
import os
import struct
import sys

import UnityPy

CLASSES = (28, 213, 687078895)


def norm(v):
    if isinstance(v, (bytes, bytearray, memoryview)):
        v = bytes(v)
        return "b:%d:%s" % (len(v), hashlib.sha1(v).hexdigest())
    if isinstance(v, bool):
        return v
    if isinstance(v, float):
        return "f:" + struct.pack("<d", v).hex()
    if isinstance(v, dict):
        return {k: norm(x) for k, x in v.items()}
    if isinstance(v, (list, tuple)):
        # UInt8 arrays compare equal whether a reader kept them as a list or bytes
        if all(type(x) is int and 0 <= x <= 255 for x in v):
            return norm(bytes(v))
        return [norm(x) for x in v]
    return v


def load(path):
    if os.path.isdir(path):
        return UnityPy.Environment(path)
    env = UnityPy.Environment()
    env.load_file(path)
    return env


def image_record(rec, fn):
    try:
        img = fn()
        rec["mode"] = img.mode
        rec["size"] = list(img.size)
        rec["sha1"] = hashlib.sha1(img.convert("RGBA").tobytes()).hexdigest()
    except Exception as e:  # noqa: BLE001
        rec["error"] = True
        rec["message"] = "%s: %s" % (type(e).__name__, e)
    return rec


def main(mode, path):
    out = sys.stdout
    if mode == "rawdecode":
        from UnityPy.export.Texture2DConverter import parse_image_data

        with open(path) as f:
            for i, line in enumerate(f):
                c = json.loads(line)
                rec = image_record(
                    {"i": i},
                    lambda: parse_image_data(
                        bytes.fromhex(c["data"]), c["width"], c["height"], c["format"], (2019, 4, 0, 0), 0, None, True
                    ),
                )
                out.write(json.dumps(rec, sort_keys=True, separators=(",", ":")) + "\n")
        return
    env = load(path)
    if mode == "objects":
        for obj in env.objects:
            rec = {"file": obj.assets_file.name, "path_id": obj.path_id, "class_id": obj.class_id}
            if obj.class_id in CLASSES:
                try:
                    rec["value"] = norm(obj.read_typetree())
                except Exception as e:  # noqa: BLE001
                    rec["error"] = "%s: %s" % (type(e).__name__, e)
            out.write(json.dumps(rec, sort_keys=True, separators=(",", ":")) + "\n")
    elif mode == "images":
        for obj in env.objects:
            if obj.class_id not in (28, 213):
                continue
            rec = {"file": obj.assets_file.name, "path_id": obj.path_id, "class_id": obj.class_id}
            image_record(rec, lambda: obj.read().image)
            out.write(json.dumps(rec, sort_keys=True, separators=(",", ":")) + "\n")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
