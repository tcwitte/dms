#!/usr/bin/env python3
"""Check ADR numbering, required MADR sections, index entries, and local links."""

from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
ADR_DIRS = (
    ROOT / "docs" / "architecture-knowledge" / "adr",
    ROOT / "docs" / "adr",
)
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
    collections = []
    records = []
    for adr_dir in ADR_DIRS:
        index = adr_dir / "README.md"
        collection_records = sorted(adr_dir.glob("ADR-*.md"))
        collections.append((index, collection_records))
        records.extend(collection_records)

        for path in collection_records:
            match = ADR_PATTERN.fullmatch(path.name)
            if match is None:
                errors.append(f"{path.relative_to(ROOT)}: invalid ADR filename")
                continue
            text = path.read_text(encoding="utf-8")
            expected_title = f"# ADR-{match.group(1)}: "
            if not text.startswith(expected_title):
                errors.append(f"{path.relative_to(ROOT)}: title must start with {expected_title!r}")
            if "**Status:** Accepted" not in text:
                errors.append(f"{path.relative_to(ROOT)}: missing accepted status")
            for section in REQUIRED_SECTIONS:
                if f"## {section}" not in text:
                    errors.append(f"{path.relative_to(ROOT)}: missing '## {section}'")

    numbers = sorted(
        int(match.group(1))
        for path in records
        if (match := ADR_PATTERN.fullmatch(path.name)) is not None
    )
    if numbers != list(range(1, len(records) + 1)):
        errors.append("ADR numbers must be unique and sequential starting at 0001")

    documents = list(records)
    for index, collection_records in collections:
        if not index.is_file():
            errors.append(f"{index.relative_to(ROOT)} is missing")
            continue

        documents.append(index)
        index_text = index.read_text(encoding="utf-8")
        indexed_records = [
            (index.parent / target.split("#", 1)[0]).resolve()
            for target in LINK_PATTERN.findall(index_text)
            if target.split("#", 1)[0]
        ]
        expected_records = [path.resolve() for path in collection_records]
        linked_records = [path for path in indexed_records if path in records]
        if sorted(linked_records) != sorted(expected_records):
            errors.append(
                f"{index.relative_to(ROOT)} must link to every ADR in its collection exactly once"
            )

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
