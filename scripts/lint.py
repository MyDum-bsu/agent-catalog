#!/usr/bin/env python3
"""Deterministic linter and secret guard for agent-catalog.

Checks:
  1. Three approved active routers within the 12-skill budget.
  2. Portable frontmatter on every skill and at most 70 lines per router.
  3. Complete indexing from library/INDEX.md through cluster and package
     indexes to the files they own.
  4. Valid internal Markdown links: zero broken relative links, zero file:// URLs,
     and zero path escapes outside the repository root.
  5. Secret guard: blocks .env files, private key files/blocks, and common API
     or OAuth token formats across text files.
  6. Schema 2 packages, unique names, source audits and the rendered startup map.
"""

from __future__ import annotations

import hashlib
import json
import re
import sys
import unicodedata
from datetime import date
from pathlib import Path
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parent.parent
MAX_ACTIVE_SKILLS = 12
MAX_ROUTER_LINES = 70
LINK_RE = re.compile(r"\[[^\]]*\]\(([^)]+)\)")
FENCE_RE = re.compile(r"```.*?```|~~~.*?~~~", re.DOTALL)
INLINE_CODE_RE = re.compile(r"`[^`\n]+`")
IGNORED_DIRS = {".git", ".catalog-add", ".venv", "venv", "node_modules", "__pycache__"}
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

# Match internal/schema and internal/lint/startup.go without a Go installation.
CLUSTERS = ("writing", "design", "research", "academic", "ops", "media", "inbox")
ACTIVE_CLUSTERS = {"catalog-router": "ops", "design-router": "design", "sdlc-router": "ops"}
# Remove this exception at W1-09b-promote. A present manifest is always checked.
LEGACY_DESIGN = {"engineering-sketchnote", "frontend-design-craft", "ml-cv-architect", "visual-skills"}
MAP_BEGIN = "<!-- catalog:begin -->"
MAP_END = "<!-- catalog:end -->"
MAP_INTRO = (
    'Find reusable skills before answering or assuming absence. '
    'Run catalog search "<intent>" then catalog show <id>. Read the full match.'
)
MAP_COMMENT = re.compile(r"<!--\s*catalog-map\s+(\{[^\r\n]*?\})\s*-->")
ID = re.compile(r"[a-z0-9]+(?:-[a-z0-9]+)*")
SEMVER = re.compile(
    r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
    r"(?:-([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*))?(?:\+[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*)?"
)


def is_ignored(path: Path) -> bool:
    rel_parts = path.relative_to(ROOT).parts
    return any(part in IGNORED_DIRS for part in rel_parts) or path.name in IGNORED_FILES


def strip_code(text: str) -> str:
    text = FENCE_RE.sub("", text)
    return INLINE_CODE_RE.sub("", text)


def require(ok: object, message: str) -> None:
    if not ok:
        raise ValueError(message)


def unique_object(pairs: list[tuple]) -> dict:
    obj = dict(pairs)
    require(len(obj) == len(pairs), "duplicate JSON key")
    return obj


def fields(obj: dict, required: str, optional: str = "") -> None:
    keys = set(required.split())
    require(isinstance(obj, dict), "expected a JSON object")
    missing = keys - obj.keys()
    require(not missing, "missing fields " + ", ".join(sorted(missing)))
    require(obj.keys() <= keys.union(optional.split()), "unknown field in JSON object")


def one_line(value: str) -> bool:
    return (isinstance(value, str) and bool(value.strip())
            and not re.search(r"[\x00-\x1f\x7f-\x9f\u2028\u2029\ud800-\udfff]", value))


def fold(value: str) -> str:
    return unicodedata.normalize("NFKC", value).casefold()


def normalize(value: str) -> str:
    # Match search, including combining marks and Russian yo.
    chars = (c if unicodedata.category(c)[0] in "LNM" else " " for c in fold(value).replace("ё", "е"))
    return " ".join("".join(chars).split())


def strings(values: list, field: str, key=fold) -> None:
    require(isinstance(values, list) and all(map(one_line, values)), f"invalid {field} array")
    names = {key(v) for v in values}
    require("" not in names and len(names) == len(values), f"empty or duplicate {field}")


def valid_id(value: str) -> bool:
    return isinstance(value, str) and len(value) <= 64 and ID.fullmatch(value) is not None


# Portable headers use plain keys, text scalars and one level of string metadata.
# Keep the stdlib gate independent of YAML loaders and their implicit coercions.
NON_TEXT = re.compile(
    r"~|null|true|false|[-+]?(?:\.inf|\.nan|0[bxo][0-9a-f_]+|"
    r"(?:[0-9][0-9_]*(?:\.[0-9_]*)?|\.[0-9_]+)(?:e[-+]?[0-9]+)?)|"
    r"[0-9]{4}-[0-9]{1,2}-[0-9]{1,2}(?:[Tt ].*)?", re.I
)
HEADER_KEYS = {"name", "description", "license", "compatibility", "metadata"}
BLOCK_SCALAR = re.compile(r"[|>][+-]?(?:\s+#.*)?")


def header_string(raw: str) -> str:
    if raw.startswith('"'):
        text, end = json.JSONDecoder().raw_decode(raw)
        require(not raw[end:].strip() or raw[end:].lstrip().startswith("#"), "invalid quoted string")
    elif raw.startswith("'"):
        match = re.fullmatch(r"'((?:[^']|'')*)'(?:\s+#.*)?", raw)
        require(match, "invalid quoted string")
        text = match[1].replace("''", "'")
    else:
        text = re.split(r"\s+#", raw, maxsplit=1)[0].strip()
        require(text and text[0] not in "&*!{[|>%#@" and ": " not in text, "expected a text scalar")
        require(not NON_TEXT.fullmatch(text), "quote non-string YAML values")
    require(not re.search(r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f\ud800-\udfff]", text),
            "invalid character in frontmatter")
    return text


def header_pair(line: str) -> tuple[str, str]:
    key, sep, value = line.partition(":")
    require(sep and key.strip(), "expected a frontmatter key")
    key = header_string(key.strip())
    require(key.casefold() not in ("allowed-tools", "<<"), "tool grants and merge keys are forbidden")
    return key, value.strip()


def check_metadata(value: str, lines: list[str]) -> None:
    if value and not value.startswith("#"):
        require(not lines, "unexpected text after inline metadata")
        metadata = json.loads(value, object_pairs_hook=unique_object)
        require(isinstance(metadata, dict), "metadata must be a string mapping")
    else:
        require(lines, "empty metadata field")
        metadata = {}
        indent = len(lines[0]) - len(lines[0].lstrip())
        for line in lines:
            require(len(line) - len(line.lstrip()) == indent, "nested metadata is not portable")
            key, raw = header_pair(line.strip())
            require(key not in metadata, "duplicate metadata field")
            metadata[key] = header_string(raw)
    for key, text in metadata.items():
        require(one_line(key) and key.casefold() not in ("allowed-tools", "<<"), "invalid metadata key")
        require(isinstance(text, str) and (not text or one_line(text)), "metadata values must be strings")


def header_blocks(lines: list[str]) -> dict[str, list[str]]:
    blocks: dict[str, list[str]] = {}
    key = ""
    in_scalar = False
    for line in lines:
        if not line.strip():
            continue
        if line.startswith(" "):
            # An indented hash is text in a block scalar and a comment in a mapping.
            if not in_scalar and line.lstrip().startswith("#"):
                continue
            require(key, "unexpected indented field")
            blocks[key].append(line)
            continue
        if line.startswith("#"):
            continue
        key, value = header_pair(line)
        require(key in HEADER_KEYS and key not in blocks, "unknown or duplicate frontmatter key")
        blocks[key] = [value]
        in_scalar = BLOCK_SCALAR.fullmatch(value) is not None
    return blocks


def parse_frontmatter(text: str) -> dict[str, str]:
    normalized = text.replace("\r\n", "\n")
    require(normalized.startswith("---\n"), "missing frontmatter")
    raw, end, _ = (normalized[4:] + "\n").partition("\n---\n")
    require(end, "unterminated frontmatter")
    require(not re.search(r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f]", raw), "control in frontmatter")
    meta: dict[str, str] = {}
    for key, (value, *lines) in header_blocks(raw.split("\n")).items():
        if key == "metadata":
            check_metadata(value, lines)
        elif BLOCK_SCALAR.fullmatch(value):
            require(key != "name", "frontmatter name must be written on one line")
            meta[key] = " ".join(line.strip() for line in lines)
        else:
            require(not lines, "use a block scalar for multiline text")
            meta[key] = header_string(value)
    require(valid_id(meta.get("name")), "missing or invalid frontmatter name")
    description = meta.get("description", "")
    require(description.strip() and len(description) <= 1024, "missing or invalid frontmatter description")
    return meta


def check_version(value: str) -> None:
    require(one_line(value), "missing version")
    if re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", value):
        date.fromisoformat(value)
        return
    match = SEMVER.fullmatch(value)
    require(match is not None, "expected SemVer or YYYY-MM-DD")
    for part in (match[1] or "").split("."):
        require(not re.fullmatch(r"0[0-9]+", part), "leading zero in numeric prerelease")


def relative_path(value: str) -> bool:
    return (one_line(value) and "\\" not in value and ":" not in value
            and all(part not in ("", ".", "..") for part in value.split("/")))


def regular_file(path: Path) -> None:
    require(path.is_file() and path.resolve() == path and path.stat().st_nlink == 1,
            f"missing file or unsafe link at {path.relative_to(ROOT)}")


def check_vendor(root: Path, source: dict) -> None:
    require(root.is_dir() and not root.is_symlink(), "missing or linked vendor directory")
    strings(source["include"], "source.include")
    require(all(map(relative_path, source["include"])), "invalid vendor include path")
    # Import scratch directories are never valid entries in a pinned payload.
    entries = list(root.rglob("*"))
    require(not any(is_ignored(p) for p in entries), "cache or dependency path in vendor directory")
    # Hash full relative names in byte order, not Path's component order.
    paths = sorted(p.relative_to(root).as_posix() for p in entries if p.is_symlink() or not p.is_dir())
    require(paths == sorted(source["include"]),
            "source.include must list every vendor file exactly")
    require(source["entry"] in source["include"], "missing vendor entry")
    digest = hashlib.sha256()
    for name in paths:
        path = root / name
        regular_file(path)
        executable = int(bool(path.stat().st_mode & 0o111))
        sha = hashlib.sha256(path.read_bytes()).hexdigest()
        digest.update(f"{name}\t{executable}\t{sha}\n".encode())
    require(digest.hexdigest() == source["sha256"], "vendor digest mismatch")


def check_repo_url(value: str) -> None:
    require(one_line(value) and not re.search(r"\s|\\|%(?![0-9a-fA-F]{2})", value), "invalid source.repo")
    repo = urlsplit(value)
    require(repo.scheme == "https" and repo.hostname and repo.path.strip("/"), "expected an HTTPS repository URL")
    require(repo.username is None and not repo.query and not repo.fragment, "unexpected credentials, query or fragment")
    # Accessing port makes urlsplit reject malformed and out-of-range ports.
    require(repo.port != 0, "invalid repository port")


def check_origin(source: dict) -> None:
    check_repo_url(source["repo"])
    for key in ("commit", "tree"):
        oid = source[key]
        require(one_line(oid) and re.fullmatch(r"[0-9a-f]{40}(?:[0-9a-f]{24})?", oid),
                f"invalid source.{key}")
    require(len(source["commit"]) == len(source["tree"]), "inconsistent Git object IDs")
    require(relative_path(source["entry"]) and source["notices"], "missing source entry or notices")


def reject_vendor(folder: Path) -> None:
    vendor = folder / "vendor"
    require(not vendor.exists() and not vendor.is_symlink(), "unexpected vendor directory or link")


def check_source(folder: Path, source: dict) -> None:
    require(isinstance(source, dict), "invalid source")
    mode = source.get("mode")
    require(mode in ("local", "external", "vendor"), "invalid source.mode")
    keys = "mode license notices"
    if mode != "local":
        keys += " repo commit tree entry"
    fields(source, keys + (" include sha256" if mode == "vendor" else ""))
    require(one_line(source["license"]), "missing source license")
    strings(source["notices"], "source.notices")
    require(all(map(relative_path, source["notices"])), "invalid notice path")
    if mode != "local":
        check_origin(source)
    if mode == "vendor":
        check_vendor(folder / "vendor", source)
    else:
        reject_vendor(folder)


def check_commands(commands: dict) -> None:
    require(isinstance(commands, dict), "runtime.commands must map operations to argv arrays")
    for op, argv in commands.items():
        require(valid_id(op), "invalid runtime operation")
        require(isinstance(argv, list) and argv and all(map(one_line, argv)), "invalid argv array")
        require(" " not in argv[0], "expected a single program name")


def check_lock(runtime: dict) -> None:
    kind = runtime["kind"]
    python_deps = kind == "python" and any(
        not re.fullmatch(r"python(?:[23](?:\.[0-9]+)*)?(?:\s*[<>=!~].+)?", dep, re.I)
        for dep in runtime["requires"]
    )
    if kind in ("uv", "node", "go") or python_deps or {"lock", "sha256"} & runtime.keys():
        sha = runtime.get("sha256")
        require(relative_path(runtime.get("lock")), "expected a relative runtime lock path")
        require(one_line(sha) and re.fullmatch("[0-9a-f]{64}", sha), "invalid runtime lock SHA-256")


def check_runtime(runtime: dict) -> None:
    fields(runtime, "kind requires commands hosts", "lock sha256")
    kind = runtime["kind"]
    require(kind in ("none", "uv", "python", "node", "go", "tool"), "invalid runtime.kind")
    strings(runtime["requires"], "runtime.requires")
    strings(runtime["hosts"], "runtime.hosts")
    require(set(runtime["hosts"]) <= {"hub", "worker", "laptop"}, "unknown runtime host")
    check_commands(runtime["commands"])
    if kind == "none":
        require(runtime == {"kind": "none", "requires": [], "hosts": [], "commands": {}},
                "runtime none must be inert")
    else:
        check_lock(runtime)


def check_package_files(folder: Path, source: dict, runtime: dict) -> None:
    if source["mode"] == "external":
        return  # Private sources are verified during prepare.
    root = folder / "vendor" if source["mode"] == "vendor" else folder
    for notice in source["notices"]:
        regular_file(root / notice)
        require((root / notice).stat().st_size > 0, "empty notice")
    if "lock" in runtime:
        lock = root / runtime["lock"]
        regular_file(lock)
        require(hashlib.sha256(lock.read_bytes()).hexdigest() == runtime["sha256"], "lock digest mismatch")


def check_identity(folder: Path, manifest: dict) -> None:
    require(valid_id(manifest["id"]) and manifest["id"] == folder.name, "ID must match directory")
    parts = folder.relative_to(ROOT).parts
    active = parts[0] == "active"
    require(len(parts) == (2 if active else 3) and manifest["tier"] == parts[0], "misplaced manifest or wrong tier")
    cluster = ACTIVE_CLUSTERS.get(folder.name) if active else parts[1]
    require(cluster in CLUSTERS and manifest["cluster"] == cluster, "wrong cluster")
    require(manifest["discovery"] == "search" or (not active and manifest["discovery"] == "explicit"),
            "invalid discovery policy")


def check_manifest(folder: Path, manifest: dict) -> None:
    fields(manifest, "schema id tier cluster discovery version entry summary aliases tags source runtime network effects")
    require(type(manifest["schema"]) is int and manifest["schema"] == 2, "expected integer schema 2")
    check_identity(folder, manifest)
    check_version(manifest["version"])
    require(manifest["entry"] == "SKILL.md" and one_line(manifest["summary"]), "invalid entry or summary")
    require(manifest["network"] in ("deny", "explicit"), "invalid network policy")
    require(manifest["effects"] in ("read", "workspace", "confirm"), "invalid effects policy")
    strings(manifest["aliases"], "aliases", normalize)
    fields(manifest["tags"], "en ru")
    for lang, tags in manifest["tags"].items():
        strings(tags, f"tags.{lang}", normalize)
        require(tags, f"empty tags.{lang}")
    check_source(folder, manifest["source"])
    check_runtime(manifest["runtime"])
    check_package_files(folder, manifest["source"], manifest["runtime"])


def package_dirs(active_skills: list[Path], errors: list[str]) -> set[Path]:
    folders = set(active_skills)
    for root, depth in ((ROOT / "active", 2), (ROOT / "library", 3)):
        # Include orphaned and misplaced manifests so they cannot escape validation.
        folders.update(p.parent for p in root.rglob("catalog.json") if not is_ignored(p))
        for skill in root.rglob("SKILL.md"):
            parts = skill.relative_to(root).parts
            if is_ignored(skill) or (len(parts) > depth and parts[depth - 1] == "vendor"):
                continue
            if len(parts) != depth:
                errors.append(f"Misplaced SKILL.md: {skill.relative_to(ROOT)}")
            else:
                folders.add(skill.parent)
    return folders


def check_skill(folder: Path, body: str) -> str:
    require(body, "missing SKILL.md for package or catalog.json")
    name = parse_frontmatter(body)["name"]
    if folder.parent == ROOT / "active":
        require(name == folder.name, "frontmatter name must match active directory")
        if folder.name.endswith("-router"):
            require(len(body.splitlines()) <= MAX_ROUTER_LINES, f"router exceeds {MAX_ROUTER_LINES} lines")
        if folder.name != "catalog-router":
            require(MAP_BEGIN not in body and MAP_END not in body, "unexpected catalog map")
    return name


def read_manifest(folder: Path, name: str) -> dict | None:
    path = folder / "catalog.json"
    legacy = folder.parent == ROOT / "library/design" and folder.name in LEGACY_DESIGN
    if legacy and not path.exists() and not path.is_symlink():
        reject_vendor(folder)
        return None
    regular_file(path)
    manifest = json.loads(path.read_text(encoding="utf-8"), object_pairs_hook=unique_object)
    check_manifest(folder, manifest)
    require(name == manifest["id"], "frontmatter name must match ID")
    return manifest


def check_audit(errors: list[str]) -> None:
    audit = ROOT / "docs/VENDOR_AUDIT.md"
    try:
        regular_file(audit)
        require(audit.read_text(encoding="utf-8").strip(), "empty audit")
    except (OSError, ValueError):
        errors.append("Nonempty docs/VENDOR_AUDIT.md required for vendor or external packages")


def check_packages(folders: set[Path], markdown: dict[Path, str], errors: list[str]) -> dict[str, str]:
    names: dict[str, Path] = {}
    examples: dict[str, str] = {}
    needs_audit = False
    for folder in sorted(folders):
        path = folder / "SKILL.md"
        try:
            name = check_skill(folder, markdown.get(path, ""))
            path = folder / "catalog.json"
            manifest = read_manifest(folder, name)
        except (OSError, ValueError, RecursionError) as exc:
            errors.append(f"{path.relative_to(ROOT)}: {exc}")
            continue
        if manifest is None:
            # Reserve legacy IDs and aliases (notably visual-skills / image).
            values = sorted({folder.name, name})
        else:
            values = [manifest["id"], *manifest["aliases"]]
            needs_audit |= manifest["source"]["mode"] != "local"
            if manifest["discovery"] == "search":
                examples[manifest["id"]] = manifest["cluster"]
        for value in values:
            key = normalize(value)
            if key in names:
                errors.append(f"{folder.relative_to(ROOT)}: duplicate ID or alias (also in {names[key]})")
            names[key] = folder.relative_to(ROOT)
    if needs_audit:
        check_audit(errors)
    return examples


def map_line(cluster: str, examples: dict[str, str]) -> str:
    path = ROOT / "library" / cluster / "INDEX.md"
    regular_file(path)
    text = path.read_text(encoding="utf-8")
    matches = MAP_COMMENT.findall(text)
    require(len(matches) == 1 and text.count("catalog-map") == 1, "expected one catalog-map comment")
    hint = json.loads(matches[0], object_pairs_hook=unique_object)
    fields(hint, "cluster hint_ru hint_en", "example_id")
    require(hint["cluster"] == cluster, "catalog-map cluster mismatch")
    for value in (hint["hint_ru"], hint["hint_en"]):
        require(one_line(value) and value == value.strip() and not re.search(r"[<>\[\]\x60*_~|]", value),
                "invalid catalog-map hint")
    line = f'{cluster} {hint["hint_ru"]} {hint["hint_en"]}'
    if "example_id" in hint:
        example = hint["example_id"]
        require(valid_id(example) and examples.get(example) == cluster,
                "catalog-map example must be a searchable package in this cluster")
        line += f" → {example}"
    return line


def check_map(examples: dict[str, str], markdown: dict[Path, str], errors: list[str]) -> None:
    lines = [MAP_BEGIN, MAP_INTRO]
    for cluster in CLUSTERS:
        try:
            lines.append(map_line(cluster, examples))
        except (OSError, ValueError, RecursionError) as exc:
            errors.append(f"library/{cluster}/INDEX.md: {exc}")
    expected = "\n".join([*lines, MAP_END, ""])
    router = ROOT / "active/catalog-router/SKILL.md"
    if router in markdown:
        body = markdown[router]
        if body.count(MAP_BEGIN) != 1 or body.count(MAP_END) != 1 or "\n" + expected not in "\n" + body:
            errors.append("active/catalog-router/SKILL.md: missing, duplicate or stale rendered catalog map")


def check_secrets(errors: list[str]) -> None:
    self_path = Path(__file__).resolve()
    for path in sorted(ROOT.rglob("*")):
        if is_ignored(path):
            continue
        rel = path.relative_to(ROOT)
        if path.is_symlink():
            errors.append(f"Symlink forbidden: {rel}")
        elif path.is_file():
            if (path.name in FORBIDDEN_FILENAMES or path.name.startswith(".env.")
                    or path.suffix.lower() in FORBIDDEN_SUFFIXES):
                errors.append(f"Forbidden secret/key file: {rel}")
            elif path != self_path and path.suffix.lower() in TEXT_SUFFIXES:
                scan_text(path, errors)


def scan_text(path: Path, errors: list[str]) -> None:
    try:
        content = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        errors.append(f"Cannot read UTF-8 text: {path.relative_to(ROOT)}")
        return
    for label, pattern in SECRET_PATTERNS:
        if pattern.search(content):
            errors.append(f"Secret guard triggered ({label}) in {path.relative_to(ROOT)}")


def read_markdown(errors: list[str]) -> dict[Path, str]:
    markdown = {}
    for path in sorted(ROOT.rglob("*.md")):
        if is_ignored(path):
            continue
        try:
            regular_file(path)
            # Preserve line endings for the exact catalog-router comparison.
            markdown[path] = path.read_bytes().decode("utf-8")
        except (OSError, ValueError):
            errors.append(f"Cannot read Markdown file: {path.relative_to(ROOT)}")
    return markdown


def check_active(errors: list[str]) -> list[Path]:
    skills = []
    for path in sorted((ROOT / "active").glob("*")):
        if is_ignored(path):
            continue
        if path.is_dir():
            skills.append(path)
        else:
            errors.append(f"Only skill directories are allowed in active/: {path.name}")
    if len(skills) > MAX_ACTIVE_SKILLS:
        errors.append(f"Active skill budget exceeded: {len(skills)} > {MAX_ACTIVE_SKILLS}")
    if {p.name for p in skills} != ACTIVE_CLUSTERS.keys():
        errors.append("Expected catalog-router, design-router and sdlc-router in active/")
    return skills


def link_target(md: Path, target: str) -> Path:
    require(not target.startswith("file://"), "Local file:// URL forbidden")
    dest = Path(target.split("#", 1)[0])
    require(not dest.is_absolute(), "Absolute path forbidden")
    resolved = (md.parent / dest).resolve()
    require(resolved.is_relative_to(ROOT), "Link escapes repository root")
    if md.is_relative_to(ROOT / "active"):
        skill = ROOT / "active" / md.relative_to(ROOT / "active").parts[0]
        require(resolved.is_relative_to(skill), "Link escapes active skill")
    require(resolved.exists(), "Broken link")
    return resolved


def check_links(markdown: dict[Path, str], errors: list[str]) -> dict[Path, set[Path]]:
    indexed_by: dict[Path, set[Path]] = {}
    for md, text in markdown.items():
        is_index = md.name == "INDEX.md" and md.is_relative_to(ROOT / "library")
        for raw in LINK_RE.findall(strip_code(text)):
            target = raw.strip()
            if not target or target.startswith(("http://", "https://", "mailto:", "#")):
                continue
            try:
                resolved = link_target(md, target)
            except (ValueError, OSError, RuntimeError) as exc:
                errors.append(f"{exc} in {md.relative_to(ROOT)} -> '{target}'")
                continue
            if is_index:
                indexed_by.setdefault(resolved, set()).add(md)
    return indexed_by


def owning_index(path: Path, packages: set[Path]) -> Path:
    library = ROOT / "library"
    parts = path.relative_to(library).parts
    if len(parts) >= 3:
        package = library / parts[0] / parts[1]
        if package in packages and path != package / "INDEX.md":
            return package / "INDEX.md"  # Includes nested resources named INDEX.md.
    # Standalone notes belong to their nearest enclosing index.
    for parent in path.parents:
        if parent == library:
            break
        index = parent / "INDEX.md"
        if index != path and index.is_file():
            return index
    return library / "INDEX.md"


def check_index_roots(packages: set[Path], errors: list[str]) -> None:
    library = ROOT / "library"
    if not (library / "INDEX.md").is_file():
        errors.append("Missing master index: library/INDEX.md")
    for cluster in sorted(library.glob("*")):
        if cluster.is_dir() and not is_ignored(cluster) and cluster.name not in CLUSTERS:
            errors.append(f"Unknown catalog-map cluster: {cluster.name}")
    for package in sorted(packages):
        if package.is_relative_to(library) and not (package / "INDEX.md").is_file():
            errors.append(f"Missing package index: {package.relative_to(ROOT)}/INDEX.md")


def check_indexes(indexed_by: dict[Path, set[Path]], packages: set[Path], errors: list[str]) -> None:
    check_index_roots(packages, errors)
    library = ROOT / "library"
    for path in sorted(library.rglob("*")):
        if is_ignored(path) or path.is_dir() or path == library / "INDEX.md":
            continue
        if path.parent == library or owning_index(path, packages) not in indexed_by.get(path, set()):
            label = "Index not linked from parent INDEX.md" if path.name == "INDEX.md" else "Unindexed library file"
            errors.append(f"{label}: {path.relative_to(ROOT)}")


def main() -> int:
    errors: list[str] = []
    check_secrets(errors)
    markdown = read_markdown(errors)
    active_skills = check_active(errors)
    packages = package_dirs(active_skills, errors)
    indexed_targets = check_links(markdown, errors)
    check_indexes(indexed_targets, packages, errors)
    examples = check_packages(packages, markdown, errors)
    check_map(examples, markdown, errors)

    print(
        f"agent-catalog lint: {len(active_skills)}/{MAX_ACTIVE_SKILLS} active skills, "
        f"{len(markdown)} markdown files, {len(indexed_targets)} indexed targets"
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
