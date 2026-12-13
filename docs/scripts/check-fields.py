#!/usr/bin/env python3
"""Fail when a settings reference table and the file's JSON Schema disagree.

Each page under content/<lang>/reference/settings/ documents one settings file,
and docs/static/schemas/v1/<file>.json is generated from the engine's rules
(ADR 0006). The tables whose first column is "Field" or "Champ" must list, by
path, exactly the fields the schema has below the file's top-level keys:

  1. a path the schema lacks fails, such as a misspelt or removed field
  2. a field of the schema no table lists fails, such as a new one
  3. a field the service does not apply yet, which the schema takes only
     empty, belongs under "Not supported yet", not in a table

A table may give its paths from the file's root (repository_secrets[].name) or
from one top-level key (slug, for teams[].slug). A row naming a list of objects,
such as `teams.required_teams[]`, lists its fields in backticks in its second
column. Top-level keys that hold a list or a map of values, such as topics, are
described in prose and are not checked.
"""

import json
import os
import re
import sys

CONTENT = os.path.join("docs", "content")
SCHEMAS = os.path.join("docs", "static", "schemas", "v1")
LANGUAGES = ("en", "fr")
HEADERS = {"Field", "Champ"}
CODE = re.compile(r"`([^`]+)`")


def is_object(node):
    return "properties" in node


def is_object_list(node):
    return is_object(node.get("items", {}))


def is_unsupported(node):
    """A field the schema takes only empty: null, "", [] or {}."""
    return node.get("maxItems") == 0 or node.get("maxProperties") == 0 or node.get("enum") == [None, ""]


def fields(node, prefix, out):
    """Record every leaf below node as path -> its schema node."""
    if is_object(node):
        for key, child in node["properties"].items():
            fields(child, f"{prefix}.{key}" if prefix else key, out)
    elif is_object_list(node):
        fields(node["items"], prefix + "[]", out)
    else:
        out[prefix] = node


def schema_fields(schema):
    """Every leaf below a top-level key that holds an object or a list of them."""
    out = {}
    for key, node in schema["properties"].items():
        if is_object(node) or is_object_list(node):
            fields(node, key, out)
    return out


def nodes(schema):
    """Every path of the schema, leaf or not, for resolving table rows."""
    out = {}

    def walk(node, prefix):
        out[prefix] = node
        if is_object(node):
            for key, child in node["properties"].items():
                walk(child, f"{prefix}.{key}" if prefix else key)
        elif is_object_list(node):
            walk(node["items"], prefix + "[]")

    walk(schema, "")
    return out


def tables(text):
    """Yield the rows of each table headed by Field or Champ, as cell lists."""
    rows = None
    for line in text.splitlines():
        if not line.startswith("|"):
            if rows:
                yield rows
            rows = None
            continue
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if rows is None:
            rows = [] if cells[0] in HEADERS else False
        elif rows is not False and not set(cells[0]) <= set("-: "):
            rows.append(cells)
    if rows:
        yield rows


def roots(schema):
    """The prefixes a table's paths may be written from: the root, or one key."""
    out = [""]
    for key, node in schema["properties"].items():
        out.append(key + "[]" if is_object_list(node) else key)
    return out


def documented(rows, schema, known):
    """Return the absolute paths a table names, and the rows it cannot place."""
    paths = []
    for cells in rows:
        match = CODE.search(cells[0])
        if match:
            paths.append((match.group(1), cells[1] if len(cells) > 1 else ""))

    def place(root):
        return [(f"{root}.{p}" if root else p, kind) for p, kind in paths]

    best = max(roots(schema), key=lambda r: sum(p in known for p, _ in place(r)))
    found, unplaced = set(), []
    for path, kind in place(best):
        if path not in known:
            unplaced.append(path)
        elif path.endswith("[]") and is_object(known[path]):
            found.update(f"{path}.{name}" for name in CODE.findall(kind))
        else:
            found.add(path)
    return found, unplaced


def check(page, schema):
    want = schema_fields(schema)
    known = nodes(schema)
    with open(page, encoding="utf-8") as handle:
        text = handle.read()
    found = set()
    problems = []
    for rows in tables(text):
        got, unplaced = documented(rows, schema, known)
        found |= got
        problems += [f"lists `{p}`, which the schema lacks" for p in unplaced]
    for path in sorted(found):
        if path not in want:
            problems.append(f"lists `{path}`, which the schema lacks")
        elif is_unsupported(want[path]):
            problems.append(f"lists `{path}`, which is not supported yet: move it to that section")
    for path, node in sorted(want.items()):
        if path not in found and not is_unsupported(node):
            problems.append(f"misses `{path}`, which the schema has")
    return problems


def main():
    failures = 0
    pages = 0
    for lang in LANGUAGES:
        directory = os.path.join(CONTENT, lang, "reference", "settings")
        for name in sorted(os.listdir(directory)):
            if not name.endswith(".md") or name == "_index.md":
                continue
            schema_path = os.path.join(SCHEMAS, name[:-3] + ".json")
            page = os.path.join(directory, name)
            if not os.path.exists(schema_path):
                print(f"{page}: no schema {schema_path}")
                failures += 1
                continue
            with open(schema_path, encoding="utf-8") as handle:
                schema = json.load(handle)
            pages += 1
            for problem in check(page, schema):
                print(f"{page}: {problem}")
                failures += 1
    if failures:
        print(f"field tables: {failures} problem(s)")
        return 1
    print(f"field tables: {pages} pages match their schemas")
    return 0


if __name__ == "__main__":
    sys.exit(main())
