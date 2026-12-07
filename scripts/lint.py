#!/usr/bin/env python3
"""Deterministic linter and secret guard for agent-catalog.

Checks:
  1. Active skill budget: active/ contains <= MAX_ACTIVE_SKILLS (12).
  2. Valid YAML frontmatter (name + description, single- or multi-line) on every
     active/*/SKILL.md, and <= 80 lines on *-router/SKILL.md files.
  3. Complete indexing: every file under library/ (except INDEX.md) is linked
     from library/INDEX.md or a cluster INDEX.md; nested INDEX.md files are linked
     from their parent INDEX.md.
  4. Valid internal Markdown links: zero broken relative links, zero file:// URLs,
     and zero path escapes outside the repository root.
  5. Secret guard: blocks .env files, private key files/blocks, and common API
     or OAuth token formats across text files.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MAX_ACTIVE_SKILLS = 12
MAX_ROUTER_LINES = 80
LINK_RE = re.compile(r"\[[^\]]*\]\(([^)]+)\)")
FENCE_RE = re.compile(r"```.*?```|~~~.*?~~~", re.DOTALL)
INLINE_CODE_RE = re.compile(r"`[^`\n]+`")
IGNORED_DIRS = {".git", ".venv", "venv", "node_modules", "__pycache__"}
IGNORED_FILES = {".DS_Store"}
TEXT_SUFFIXES = {".md", ".yaml", ".yml", ".py", ".sh", ".json", ".toml", ".txt", ".css", ".js", ".ts"}

SECRET_PATTERNS: list[tuple[str, re.Pattern[str]]] = [
    ("Private key block", re.compile(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----")),
    ("GitHub classic/OAuth token", re.compile(r"\bgh[pousr]_[A-Za-z0-9_]{20,}\b")),
    ("GitHub fine-grained PAT", re.compile(r"\bgithub_pat_[A-Za-z0-9_]{20,}\b")),
    ("OpenAI/Anthropic API key", re.compile(r"\bsk-(?:proj-|ant-)?[A-Za-z0-9_-]{20,}\b")),
    ("Google/Firebase API key", re.compile(r"\bAIza[0-9A-Za-z_-]{35}\b")),
    ("AWS Access Key ID", re.compile(r"\bAKIA[0-9A-Z]{16}\b")),
    ("Slack token", re.compile(r"\bxox[baprs]-[0-9A-Za-z-]{15,}\b")),
    ("Telegram bot token", re.compile(r"\b\d{8,11}:AA[0-9A-Za-z_-]{30,}\b")),
]
FORBIDDEN_FILENAMES = {".env", ".env.local", ".env.production", "id_rsa", "id_ed25519", "credentials.json"}
FORBIDDEN_SUFFIXES = {".pem", ".key"}


def is_ignored(path: Path) -> bool:
    rel_parts = path.relative_to(ROOT).parts
    return any(part in IGNORED_DIRS for part in rel_parts) or path.name in IGNORED_FILES


def strip_code(text: str) -> str:
    text = FENCE_RE.sub("", text)
    return INLINE_CODE_RE.sub("", text)


def parse_frontmatter(text: str) -> dict[str, str]:
    normalized = text.replace("\r\n", "\n")
    if not normalized.startswith("---\n"):
        return {}
    end = normalized.find("\n---", 4)
    if end == -1:
        return {}
    meta: dict[str, str] = {}
    lines = normalized[4:end].splitlines()
    i = 0
    while i < len(lines):
        line = lines[i]
        if ":" in line and not line.startswith((" ", "\t")):
            k, v = line.split(":", 1)
            key = k.strip()
            val = v.strip()
            if val in {"|", ">", "|-", ">-", "|+", ">+"}:
                block: list[str] = []
                i += 1
                while i < len(lines) and (lines[i].startswith((" ", "\t")) or lines[i].strip() == ""):
                    block.append(lines[i].strip())
                    i += 1
                meta[key] = " ".join(part for part in block if part).strip()
                continue
            meta[key] = val.strip('"').strip("'")
        i += 1
    return meta


def main() -> int:
    errors: list[str] = []
    self_path = Path(__file__).resolve()
    root_resolved = ROOT.resolve()

    # 1. Secret guard across repository files
    for p in sorted(ROOT.rglob("*")):
        if is_ignored(p) or not p.is_file():
            continue
        if (
            p.name in FORBIDDEN_FILENAMES
            or p.name.startswith(".env.")
            or p.suffix.lower() in FORBIDDEN_SUFFIXES
        ):
            errors.append(f"Forbidden secret/key file: {p.relative_to(ROOT)}")
            continue
        if p.resolve() != self_path and p.suffix.lower() in TEXT_SUFFIXES:
            try:
                content = p.read_text(encoding="utf-8", errors="ignore")
            except OSError:
                continue
            for label, pat in SECRET_PATTERNS:
                if pat.search(content):
                    errors.append(f"Secret guard triggered ({label}) in {p.relative_to(ROOT)}")

    # 2. Active skill checks
    active_dir = ROOT / "active"
    active_skills = (
        sorted(p for p in active_dir.iterdir() if p.is_dir() and not is_ignored(p))
        if active_dir.exists()
        else []
    )
    if len(active_skills) > MAX_ACTIVE_SKILLS:
        errors.append(f"Active skill budget exceeded: {len(active_skills)} > {MAX_ACTIVE_SKILLS}")

    for skill_dir in active_skills:
        sf = skill_dir / "SKILL.md"
        if not sf.exists():
            errors.append(f"Missing SKILL.md in active/{skill_dir.name}")
            continue
        text = sf.read_text(encoding="utf-8")
        meta = parse_frontmatter(text)
        if not meta.get("name"):
            errors.append(f"Missing frontmatter 'name' in {sf.relative_to(ROOT)}")
        elif meta["name"] != skill_dir.name:
            errors.append(f"Frontmatter name '{meta['name']}' != directory '{skill_dir.name}'")
        if not meta.get("description"):
            errors.append(f"Missing frontmatter 'description' in {sf.relative_to(ROOT)}")
        lines = text.splitlines()
        if skill_dir.name.endswith("-router") and len(lines) > MAX_ROUTER_LINES:
            errors.append(
                f"Router skill exceeds {MAX_ROUTER_LINES} lines ({len(lines)}): {sf.relative_to(ROOT)}"
            )

    # 3. Markdown link integrity and library index collection
    library_dir = ROOT / "library"
    library_resolved = library_dir.resolve()
    md_files = sorted(p for p in ROOT.rglob("*.md") if not is_ignored(p))
    indexed_targets: set[Path] = set()

    for md in md_files:
        cleaned = strip_code(md.read_text(encoding="utf-8"))
        is_library_index = md.name == "INDEX.md" and md.resolve().is_relative_to(library_resolved)
        for target_raw in LINK_RE.findall(cleaned):
            target = target_raw.strip()
            if not target or target.startswith(("http://", "https://", "mailto:", "#")):
                continue
            if target.startswith("file://"):
                errors.append(f"Local file:// URL forbidden in {md.relative_to(ROOT)} -> '{target}'")
                continue
            target_path_str = target.split("#", 1)[0]
            if not target_path_str:
                continue
            resolved = (md.parent / target_path_str).resolve()
            if not resolved.is_relative_to(root_resolved):
                errors.append(f"Link escapes repository root in {md.relative_to(ROOT)} -> '{target}'")
                continue
            if not resolved.exists():
                errors.append(f"Broken link in {md.relative_to(ROOT)} -> '{target}'")
            elif is_library_index:
                indexed_targets.add(resolved)

    # 4. Complete indexing under library/
    if not (library_dir / "INDEX.md").exists():
        errors.append("Missing master index: library/INDEX.md")
    else:
        for path in sorted(library_dir.rglob("*")):
            if not path.is_file() or is_ignored(path):
                continue
            if path.name == "INDEX.md":
                if path != (library_dir / "INDEX.md") and path.resolve() not in indexed_targets:
                    errors.append(
                        f"Cluster index not linked from parent INDEX.md: {path.relative_to(ROOT)}"
                    )
                continue
            if path.resolve() not in indexed_targets:
                errors.append(f"Unindexed library file: {path.relative_to(ROOT)}")

    print(
        f"agent-catalog lint: {len(active_skills)}/{MAX_ACTIVE_SKILLS} active skills, "
        f"{len(md_files)} markdown files, {len(indexed_targets)} indexed targets"
    )
    for e in errors:
        print(f"  ERROR: {e}")

    if errors:
        print(f"FAILED ({len(errors)} error(s))")
        return 1
    print("PASS (0 errors)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
