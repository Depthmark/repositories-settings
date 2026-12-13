#!/usr/bin/env python3
"""check-jsonschema's verdict on the schema corpus of internal/config.

Every valid/ and engine-only/ file must pass the schema of its settings file,
and every invalid/ and schema-only/ file must fail it: with a schema error, or
with a parse error under the three rules a YAML parser enforces before any
schema. TestCorpus_* in internal/config gives the engine's verdict on the same
files, so the two together prove the schemas and the engine agree (ADR 0006).

Usage, from anywhere:

    python3 .github/scripts/check-schemas.py

CHECK_JSONSCHEMA names the check-jsonschema binary; CI pins its version.
"""

import json
import os
import pathlib
import subprocess
import sys
from collections import defaultdict

ROOT = pathlib.Path(__file__).resolve().parents[2]
SCHEMAS = ROOT / "docs" / "static" / "schemas" / "v1"
CORPUS = ROOT / "internal" / "config" / "testdata" / "settings"
BINARY = os.environ.get("CHECK_JSONSCHEMA", "check-jsonschema")

# Rules a YAML parser refuses before a schema sees the document.
PARSE_RULES = {"syntax", "documents", "duplicate_key"}


def expectation(path):
    """Return (passes, parse_error_allowed) for a fixture."""
    kind = path.relative_to(CORPUS).parts[0]
    if kind in ("valid", "engine-only"):
        return True, False
    if kind == "schema-only":
        return False, False
    if kind == "invalid":
        return False, path.parent.name in PARSE_RULES
    raise SystemExit(f"{path}: not under valid/, invalid/, engine-only/ or schema-only/")


def run(args):
    return subprocess.run([BINARY, *args], capture_output=True, text=True, cwd=ROOT)


def main():
    schemas = sorted(SCHEMAS.glob("*.json"))
    meta = run(["--check-metaschema", *[str(s) for s in schemas]])
    if meta.returncode != 0:
        print(meta.stdout + meta.stderr)
        print("schema corpus: a schema is not valid JSON Schema 2020-12")
        return 1

    by_schema = defaultdict(list)
    for path in sorted(CORPUS.rglob("*.yml")):
        stem = path.name.split(".", 1)[0]
        by_schema[SCHEMAS / f"{stem}.json"].append(path)

    failures = []
    for schema, paths in sorted(by_schema.items()):
        if not schema.exists():
            failures.extend(f"{p.relative_to(ROOT)}: no schema {schema.name}" for p in paths)
            continue
        result = run(["-o", "json", "--schemafile", str(schema), *[str(p) for p in paths]])
        try:
            report = json.loads(result.stdout)
        except json.JSONDecodeError:
            print(result.stdout + result.stderr)
            return 1
        errors = {pathlib.Path(e["filename"]).resolve() for e in report.get("errors", [])}
        parse_errors = {pathlib.Path(e["filename"]).resolve() for e in report.get("parse_errors", [])}
        for path in paths:
            passes, parse_allowed = expectation(path)
            name = path.relative_to(ROOT)
            if path in parse_errors and not parse_allowed:
                failures.append(f"{name}: does not parse, so the schema never judged it")
            elif passes and path in errors:
                failures.append(f"{name}: the schema refuses it, and should accept it")
            elif not passes and path not in errors and path not in parse_errors:
                failures.append(f"{name}: the schema accepts it, and should refuse it")

    files = sum(len(p) for p in by_schema.values())
    if failures:
        print("\n".join(failures))
        print(f"schema corpus: {len(failures)} of {files} files disagree")
        return 1
    print(f"schema corpus: {files} files, {len(schemas)} schemas, all as expected")
    return 0


if __name__ == "__main__":
    sys.exit(main())
