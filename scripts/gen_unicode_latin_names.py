#!/usr/bin/env python3
"""Generate pkg/parser/unicode_latin_names.go from the Unicode Character
Database (precomposed Latin blocks, stable since Unicode 1.1).

Regenerate with:

    python3 scripts/gen_unicode_latin_names.py pkg/parser/unicode_latin_names.go

The script writes to a temporary file and replaces the destination only
after generation succeeds.
"""

import sys
import tempfile
import unicodedata
import os


def main():
    if len(sys.argv) != 2:
        print(f"Usage: {sys.argv[0]} <output-file>", file=sys.stderr)
        return 1
    dest = sys.argv[1]

    lines = [
        "package parser",
        "",
        "// Code generated from the Unicode Character Database (precomposed",
        "// Latin blocks U+0080..U+02BF, stable since Unicode 1.1). DO NOT EDIT.",
        "// Regenerate with:",
        "//",
        "//\tpython3 scripts/gen_unicode_latin_names.py pkg/parser/unicode_latin_names.go",
        "",
        "// unicodeLatinNames maps precomposed Latin letter names to their",
        "// runes, for Python \\N{...} docstring escape decoding.",
        "var unicodeLatinNames = map[string]rune{",
    ]
    entries = []
    for cp in range(0x80, 0x2C0):
        try:
            name = unicodedata.name(chr(cp))
        except ValueError:
            continue
        if name.startswith("LATIN ") and "WITH" in name:
            entries.append((name, cp))
    for name, cp in sorted(entries):
        lines.append(f'\t"{name}": \'\\u{cp:04X}\',')
    lines.append("}")
    content = "\n".join(lines) + "\n"

    fd, tmp = tempfile.mkstemp(
        dir=os.path.dirname(dest) or ".", prefix=".unicode_latin_names.",
    )
    try:
        with os.fdopen(fd, "w") as f:
            f.write(content)
        os.replace(tmp, dest)
    except BaseException:
        os.unlink(tmp)
        raise
    print(f"Wrote {len(entries)} entries to {dest}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
