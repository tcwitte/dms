#!/usr/bin/env python3
"""Check ADR numbering, required MADR sections, index entries, and local links."""

from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
ADR_DIR = ROOT / "docs" / "adr"
INDEX = ADR_DIR / "README.md"
ADR_PATTERN = re.compile(r"ADR-(\d{4})-[a-z0-9-]+\.md$")
LINK_PATTERN = re.compile(r"(?<!!)\[[^\]]*\]\(([^)]+)\)")
REQUIRED_SECTIONS = (
    "Context and Problem Statement",
    "Considered Options",
    "Decision Outcome",
    "Consequences",
)


def main() -> int:
    errors = []
    records = sorted(ADR_DIR.glob("ADR-*.md"))
    numbers = []
    for path in records:
        match = ADR_PATTERN.fullmatch(path.name)
        if match is None:
            errors.append(f"{path.relative_to(ROOT)}: invalid ADR filename")
            continue
        numbers.append(int(match.group(1)))
        text = path.read_text(encoding="utf-8")
        expected_title = f"# ADR-{match.group(1)}: "
        if not text.startswith(expected_title):
            errors.append(f"{path.relative_to(ROOT)}: title must start with {expected_title!r}")
        if "**Status:** Accepted" not in text:
            errors.append(f"{path.relative_to(ROOT)}: missing accepted status")
        for section in REQUIRED_SECTIONS:
            if f"## {section}" not in text:
                errors.append(f"{path.relative_to(ROOT)}: missing '## {section}'")

    if numbers != list(range(1, len(records) + 1)):
        errors.append("ADR numbers must be unique and sequential starting at 0001")

    if not INDEX.is_file():
        errors.append("docs/adr/README.md is missing")
        documents = records
    else:
        documents = [INDEX, *records]
        index_text = INDEX.read_text(encoding="utf-8")
        index_links = [
            target.split("#", 1)[0]
            for target in LINK_PATTERN.findall(index_text)
            if target.split("#", 1)[0].startswith("ADR-")
        ]
        expected_links = [path.name for path in records]
        if sorted(index_links) != sorted(expected_links):
            errors.append("ADR index must link to every ADR file exactly once")

    for document in documents:
        text = document.read_text(encoding="utf-8")
        for target in LINK_PATTERN.findall(text):
            target = target.strip()
            if target.startswith(("https://", "http://", "mailto:", "#")):
                continue
            local_target = target.split("#", 1)[0]
            if not local_target:
                continue
            if not (document.parent / local_target).exists():
                errors.append(
                    f"{document.relative_to(ROOT)}: broken local link {target!r}"
                )

    if errors:
        print("\n".join(f"ERROR: {error}" for error in errors), file=sys.stderr)
        return 1
    print(f"Checked {len(records)} ADRs and their local links.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
