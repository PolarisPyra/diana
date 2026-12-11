
# Dumps the SQLAlchemy metadata of the ported ARTEMiS modules as JSON.
# Run from the Python ARTEMiS checkout with its venv:
#   cd ~/Projects/artemis && .venv/bin/python /path/to/diana/tools/schemagen/dump.py > out.json
import json, sys, os
sys.path.insert(0, os.getcwd())
import importlib
from core.data.schema import metadata
mods = {
  "core": ["core.data.schema.base", "core.data.schema.user", "core.data.schema.card", "core.data.schema.arcade"],
  "chuni": ["titles.chuni.schema.profile", "titles.chuni.schema.score", "titles.chuni.schema.item", "titles.chuni.schema.static", "titles.chuni.schema.client", "titles.chuni.schema.cozynet"],
  "ongeki": ["titles.ongeki.schema.profile", "titles.ongeki.schema.score", "titles.ongeki.schema.item", "titles.ongeki.schema.static", "titles.ongeki.schema.log", "titles.ongeki.schema.cozynet"],
  "mai2": ["titles.mai2.schema.profile", "titles.mai2.schema.score", "titles.mai2.schema.item", "titles.mai2.schema.static"],
}
from sqlalchemy import Table
owner = {}
for group, ms in mods.items():
    for m in ms:
        mod = importlib.import_module(m)
        for name, obj in vars(mod).items():
            if isinstance(obj, Table) and obj.name not in owner:
                owner[obj.name] = (group, m)

def tdesc(t):
    out = {"name": t.name, "group": owner.get(t.name, ("?", "?"))[0], "module": owner.get(t.name, ("?","?"))[1], "columns": [], "pk": [c.name for c in t.primary_key.columns], "uniques": [], "indexes": [], "fks": []}
    for c in t.columns:
        d = None
        if c.default is not None:
            if c.default.is_scalar: d = {"scalar": c.default.arg if not isinstance(c.default.arg, (bytes,)) else None}
            elif c.default.is_callable: d = {"callable": getattr(c.default.arg, "__name__", str(c.default.arg))}
            elif c.default.is_clause_element: d = {"clause": str(c.default.arg)}
        ou = None
        if c.onupdate is not None:
            ou = str(c.onupdate.arg) if c.onupdate.is_clause_element else repr(c.onupdate.arg)
        sd = None
        if c.server_default is not None:
            a = c.server_default.arg
            sd = a if isinstance(a, str) else str(a)
        out["columns"].append({"name": c.name, "type": repr(c.type), "nullable": c.nullable, "pk": c.primary_key, "autoinc": c.autoincrement, "default": d, "server_default": sd, "onupdate": ou})
    from sqlalchemy import UniqueConstraint, ForeignKeyConstraint
    for con in t.constraints:
        if isinstance(con, UniqueConstraint):
            out["uniques"].append({"name": con.name, "cols": [c.name for c in con.columns]})
        if isinstance(con, ForeignKeyConstraint):
            out["fks"].append({"name": con.name, "cols": [c.name for c in con.columns], "ref": con.referred_table.name, "refcols": [e.column.name for e in con.elements], "ondelete": con.ondelete, "onupdate": con.onupdate})
    for ix in t.indexes:
        out["indexes"].append({"name": ix.name, "cols": [c.name for c in ix.columns], "unique": ix.unique})
    for c in t.columns:
        if c.unique:
            out["uniques"].append({"name": None, "cols": [c.name]})
    return out

tables = [tdesc(t) for t in metadata.sorted_tables if t.name in owner]
json.dump({"tables": tables}, sys.stdout, indent=1, default=str)
