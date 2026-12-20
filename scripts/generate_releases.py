#!/usr/bin/env python3
"""Generate releases.md from GitHub Releases across leapkit/core and leapkit/tools."""

from __future__ import annotations

import json
import os
import re
import sys
import urllib.request
from pathlib import Path

REPOS = [
    ("core", "leapkit/core"),
    ("tools", "leapkit/tools"),
]

ROOT = Path(__file__).resolve().parent.parent
OUT_FILE = ROOT / "releases.md"


def fetch_releases(repo: str) -> list[dict]:
    url = f"https://api.github.com/repos/{repo}/releases?per_page=100"
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "leapkit-docs-release-generator",
    }
    token = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN")
    if token:
        headers["Authorization"] = f"Bearer {token}"

    req = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8"))


def shift_headings(body: str) -> str:
    """Shift Markdown headings down so release entries stay at ##."""
    lines = []
    in_fence = False
    for raw_line in body.replace("\r\n", "\n").split("\n"):
        stripped = raw_line.lstrip()
        if stripped.startswith("```") or stripped.startswith("~~~"):
            in_fence = not in_fence
            lines.append(raw_line)
            continue

        if not in_fence:
            match = re.match(r"^(#{1,4})\s+(.*)$", raw_line)
            if match:
                level = min(len(match.group(1)) + 2, 6)
                lines.append(f"{'#' * level} {match.group(2)}")
                continue

        lines.append(raw_line)
    return "\n".join(lines).strip()


def build_markdown(entries: list[dict]) -> str:
    parts = [
        "---",
        'title: "Releases"',
        "index: 3",
        "---",
        "",
        "A chronological feed of releases across [**leapkit/core**](https://github.com/leapkit/core/releases) and [**leapkit/tools**](https://github.com/leapkit/tools/releases).",
        "",
    ]

    for entry in entries:
        label = entry["label"]
        tag = entry["tag_name"]
        date = (entry["published_at"] or entry["created_at"] or "")[:10]
        html_url = entry["html_url"]
        body = shift_headings(entry.get("body") or "")

        parts.append(f"## `{label}` {tag} — {date}")
        parts.append("")
        parts.append(f"[View release on GitHub]({html_url})")
        parts.append("")
        if body:
            parts.append(body)
            parts.append("")
        parts.append("---")
        parts.append("")

    return "\n".join(parts).rstrip() + "\n"


def main() -> int:
    entries: list[dict] = []
    for label, repo in REPOS:
        for rel in fetch_releases(repo):
            if rel.get("draft"):
                continue
            rel["label"] = label
            entries.append(rel)

    entries.sort(
        key=lambda r: r.get("published_at") or r.get("created_at") or "",
        reverse=True,
    )

    OUT_FILE.write_text(build_markdown(entries), encoding="utf-8")
    print(f"Wrote {len(entries)} releases to {OUT_FILE}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
