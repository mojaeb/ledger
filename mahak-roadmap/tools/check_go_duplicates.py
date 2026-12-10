#!/usr/bin/env python3
"""Poor man's compile check for environments without a Go toolchain.

Reports top-level Go declarations (funcs, methods, types, vars, consts) that appear more than once in
the same package directory. This catches the most common mistake of writing code without compiling:
adding a type/function whose name already exists (or overwriting an existing file).

Usage:  python3 mahak-roadmap/tools/check_go_duplicates.py goledger
Generated *.pb.go files and blank identifiers are ignored.
"""
import collections
import os
import re
import sys

root_dir = sys.argv[1] if len(sys.argv) > 1 else "."
found = 0
for root, _, files in os.walk(root_dir):
    if "/.git" in root or "node_modules" in root:
        continue
    decl = collections.defaultdict(list)
    for f in (x for x in files if x.endswith(".go") and not x.endswith(".pb.go")):
        src = open(os.path.join(root, f), encoding="utf-8", errors="ignore").read().replace("\r\n", "\n")
        pkg = re.search(r"^package (\w+)", src, re.M)
        pkg = (pkg.group(1) if pkg else "?").replace("_test", "")
        for m in re.finditer(r"^func (\w+)\(", src, re.M):
            decl[(pkg, m.group(1))].append(f)
        for m in re.finditer(r"^func \(\s*\w*\s*\*?(\w+)(?:\[[^\]]*\])?\)\s+(\w+)\(", src, re.M):
            decl[(pkg, m.group(1) + "." + m.group(2))].append(f)
        for m in re.finditer(r"^(?:type|var|const) (\w+)", src, re.M):
            decl[(pkg, m.group(1))].append(f)
        for blk in re.finditer(r"^(?:var|const) \(\n(.*?)\n\)", src, re.M | re.S):
            for line in blk.group(1).split("\n"):
                mm = re.match(r"^\t(\w+)\b(?:\s|,|=)", line)
                if mm:
                    decl[(pkg, mm.group(1))].append(f)
    for (pkg, name), fs in decl.items():
        if len(fs) > 1 and name not in ("_", "init", "main"):
            print(f"{root}: {name} declared {len(fs)} times in {sorted(set(fs))}")
            found += 1
print(f"{found} duplicate declaration(s)")
sys.exit(1 if found else 0)
