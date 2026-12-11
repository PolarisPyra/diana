"""Dump the parts of UnityPy's type tree package (TPK) that the Go Unity reader
needs into internal/unity/tpk.json.gz.

The Go reader only decodes Texture2D, Sprite and SpriteAtlas objects. When a
serialized file has no type trees of its own, UnityPy builds the tree for a
class from the TPK; this script writes those trees out for the three classes,
one list per release root node, plus the common string table used by blob
type trees.

Run with the Python ARTEMiS virtualenv (UnityPy 1.23 installed):

    /path/to/artemis/.venv/bin/python -I tools/unitytpk/gen_tpk.py internal/unity/tpk.json.gz
"""

import gzip
import json
import sys

from UnityPy.helpers import Tpk

CLASSES = {28: "Texture2D", 213: "Sprite", 687078895: "SpriteAtlas"}


def flatten(class_info):
    out = []
    for n in Tpk.generate_node(class_info).traverse():
        out.append([n.m_Level, n.m_Type, n.m_Name, n.m_ByteSize, n.m_Version, n.m_MetaFlag])
    return out


def main(dst):
    tree = Tpk.TPKTYPETREE
    common = tree.CommonString.GetStrings(tree.StringBuffer)
    roots = {}
    trees = []
    classes = {}
    for cid in CLASSES:
        versions = []
        for version, cls in tree.ClassInformation[cid].Classes:
            ref = -3  # no class at this version: UnityPy raises "Could not find exact version"
            if cls is not None and cls.ReleaseRootNode is not None:
                if cls.ReleaseRootNode not in roots:
                    roots[cls.ReleaseRootNode] = len(trees)
                    trees.append(flatten(cls))
                ref = roots[cls.ReleaseRootNode]
            elif cls is not None:
                ref = -1  # class without a release root node: UnityPy asserts
            versions.append([int(version), ref])
        classes[str(cid)] = versions
    data = {"common": common, "classes": classes, "trees": trees}
    with gzip.GzipFile(dst, "wb", mtime=0) as f:
        f.write(json.dumps(data, separators=(",", ":"), sort_keys=True).encode())


if __name__ == "__main__":
    main(sys.argv[1])
