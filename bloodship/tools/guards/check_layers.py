#!/usr/bin/env python3
"""Keeps the framework's layers apart: app, then ship, then nothing of ours; hosts on top of both.

Checks what each package declares in `deps` and what its files use. See docs/architecture.md.
"""
import re, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OURS = {"app", "ship", "runtime", "desktop", "android", "ios", "web", "bench", "bloodship"}
HOST = {"app", "ship", "runtime"}
MAY_USE = {
    "framework/ship": set(),
    "framework/runtime": {"app", "ship"},
    "framework/hosts/desktop": HOST,
    "framework/hosts/android": HOST,
    "framework/hosts/ios": HOST,
    "framework/hosts/web": HOST,
    "cli": set(),
}


def problems(root=ROOT):
    rules = dict(MAY_USE)
    for t in sorted((root / "templates").iterdir()):
        if t.is_dir():
            rules[f"templates/{t.name}/app"] = {"ship"}
    for h in sorted((root / "framework/hosts").iterdir()):
        if h.is_dir() and f"framework/hosts/{h.name}" not in rules:
            yield f"framework/hosts/{h.name}: new host, add it to MAY_USE"
    for folder, allowed in rules.items():
        me = {"ship": "ship", "cli": "bloodship"}.get(Path(folder).name, Path(folder).name)
        for file in sorted((root / folder).glob("*.blood")):
            if file.name == "package.blood":
                for dep in re.findall(r'Dep \{ name: "([\w.]+)"', file.read_text()):
                    if dep in OURS - allowed:
                        yield f"{folder}/{file.name}: must not depend on `{dep}`"
                continue
            for n, line in enumerate(file.read_text().split("\n"), 1):
                code = re.sub(r'"(\\.|[^"\\])*"|//.*', "", line)
                for name in re.findall(r"(?<![\w.])(\w+)\.\w", code):
                    if name in OURS - allowed - {me} and not (folder == "cli" or name in local(file)):
                        yield f"{folder}/{file.name}:{n}: must not use `{name}`"
        if folder.startswith(("templates/", "framework/ship")) and "caps: []" not in (root / folder / "package.blood").read_text():
            yield f"{folder}/package.blood: `caps` must stay empty, wishes go through ship.Fx"


def local(file):
    return set(re.findall(r"\b(?:let|mut) (\w+)\b", file.read_text()))


if __name__ == "__main__":
    found = list(problems())
    print("\n".join(found) if found else "ok: layers")
    sys.exit(bool(found))
