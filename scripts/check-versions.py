#!/usr/bin/env python3
"""Verify version-bearing files match the release-please manifest."""

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
VERSION_RE = re.compile(r"\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?")


def jsonpath_get(data, path):
    if not path.startswith("$."):
        raise ValueError(f"unsupported jsonpath: {path}")
    for key in path[2:].split("."):
        if isinstance(data, list):
            data = data[int(key)]
        else:
            data = data[key]
    return data


def main():
    config = json.loads((ROOT / "release-please-config.json").read_text())
    manifest = json.loads((ROOT / ".release-please-manifest.json").read_text())
    failures = []

    for pkg, pkg_config in config.get("packages", {}).items():
        expected = manifest.get(pkg)
        if expected is None:
            failures.append(f"manifest missing package {pkg!r}")
            continue

        for extra in pkg_config.get("extra-files", []):
            path = ROOT / extra["path"]
            if not path.exists():
                failures.append(f"{extra['path']}: file not found")
                continue

            kind = extra.get("type", "generic")
            if kind == "json":
                actual = jsonpath_get(json.loads(path.read_text()), extra["jsonpath"])
                if actual != expected:
                    failures.append(
                        f"{extra['path']} ({extra['jsonpath']}): {actual} != {expected}"
                    )
            else:
                found = in_block = False
                for line in path.read_text().splitlines():
                    if "x-release-please-start-version" in line:
                        in_block = True
                        continue
                    if "x-release-please-end" in line:
                        in_block = False
                        continue
                    match = VERSION_RE.search(line)
                    if "x-release-please-version" not in line and not (in_block and match):
                        continue
                    found = True
                    if not match or match.group(0) != expected:
                        actual = match.group(0) if match else "none"
                        failures.append(f"{extra['path']}: {actual} != {expected}")
                if not found:
                    failures.append(
                        f"{extra['path']}: no x-release-please-version marker found"
                    )

    if failures:
        print("Version drift detected:", file=sys.stderr)
        for failure in failures:
            print(f"  - {failure}", file=sys.stderr)
        return 1

    print("All version-bearing files match the release-please manifest.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
