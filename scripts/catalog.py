#!/usr/bin/env python3
"""Command-line interface for agent-catalog.

Subcommands:
  catalog status                          Show git state, lint result, and symlink status
  catalog path                            Print absolute path to the catalog root
  catalog list [cluster]                  Print library/INDEX.md or a cluster INDEX.md
  catalog search <query> [--limit 10]     Ranked keyword search across library/
  catalog add --cluster C --slug S ...    Add or update a library entry, update INDEX.md, lint, commit
  catalog lint                            Run the catalog linter
  catalog sync [--dry-run] [--no-pull]    Pull upstream, lint, and update active/ symlinks
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LIBRARY_DIR = ROOT / "library"
SCRIPTS_DIR = ROOT / "scripts"
SLUG_RE = re.compile(r"^[a-z0-9][a-z0-9-]*(\.[a-z0-9]+)?$")
CLUSTER_RE = re.compile(r"^[a-z0-9][a-z0-9-]*$")
FORBIDDEN_CLUSTERS = {"active", "scripts", "git", ".git", "agents"}
IGNORED_DIRS = {"__pycache__", ".git", ".venv", "venv"}


def run(
    cmd: list[str], *, cwd: Path = ROOT, check: bool = True, capture: bool = True
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(cmd, cwd=str(cwd), check=check, text=True, capture_output=capture)


def get_upstream() -> tuple[str, str] | None:
    """Return (remote, branch) for the current branch upstream, or None if local-only."""
    if not (ROOT / ".git").exists():
        return None
    res = run(["git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"], check=False)
    if res.returncode != 0 or "/" not in res.stdout.strip():
        return None
    remote, branch = res.stdout.strip().split("/", 1)
    return remote, branch


def git_pull_rebase() -> tuple[bool, str]:
    upstream = get_upstream()
    if upstream is None:
        return True, "no upstream configured (local-only)"
    remote, branch = upstream
    res = run(["git", "pull", "--rebase", "--autostash", remote, branch], check=False)
    if res.returncode != 0:
        return False, (res.stderr or res.stdout).strip()
    return True, (res.stdout.strip() or "up to date")


def cmd_path(_args: argparse.Namespace) -> int:
    print(ROOT)
    return 0


def cmd_lint(_args: argparse.Namespace) -> int:
    res = run([sys.executable, str(SCRIPTS_DIR / "lint.py")], check=False, capture=False)
    return res.returncode


def cmd_list(args: argparse.Namespace) -> int:
    if args.cluster:
        cluster_idx = LIBRARY_DIR / args.cluster / "INDEX.md"
        if cluster_idx.exists():
            print(cluster_idx.read_text(encoding="utf-8").rstrip())
            return 0
        cluster_dir = LIBRARY_DIR / args.cluster
        if cluster_dir.is_dir():
            for p in sorted(cluster_dir.rglob("*")):
                if p.is_file() and not any(part in IGNORED_DIRS for part in p.parts):
                    print(p.relative_to(LIBRARY_DIR))
            return 0
        print(f"Cluster not found: {args.cluster}", file=sys.stderr)
        return 1
    master = LIBRARY_DIR / "INDEX.md"
    print(master.read_text(encoding="utf-8").rstrip())
    return 0


def cmd_status(_args: argparse.Namespace) -> int:
    print(f"Catalog root : {ROOT}")
    if (ROOT / ".git").exists():
        head = run(["git", "log", "-n", "1", "--oneline"], check=False).stdout.strip()
        upstream = get_upstream()
        upstream_str = f"{upstream[0]}/{upstream[1]}" if upstream else "(none)"
        dirty = run(["git", "status", "--porcelain"], check=False).stdout.strip()
        print(f"Git HEAD     : {head}")
        print(f"Git upstream : {upstream_str}")
        print(f"Working tree : {'DIRTY' if dirty else 'clean'}")
    print("")
    lint_rc = run([sys.executable, str(SCRIPTS_DIR / "lint.py")], check=False, capture=False).returncode
    print("")
    sync_rc = run([sys.executable, str(SCRIPTS_DIR / "sync.py"), "--status"], check=False, capture=False).returncode
    return 0 if (lint_rc == 0 and sync_rc == 0) else 1


def strip_md_inline(text: str) -> str:
    return re.sub(r"[*_`]+", "", text).strip()


def parse_index_summaries() -> dict[Path, str]:
    summaries: dict[Path, str] = {}
    link_re = re.compile(r"\[[^\]]+\]\(([^)]+)\)")
    for idx in LIBRARY_DIR.rglob("INDEX.md"):
        for line in idx.read_text(encoding="utf-8").splitlines():
            if not line.startswith("|"):
                continue
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            if len(cells) < 2:
                continue
            for m in link_re.findall(line):
                if m.startswith(("http://", "https://", "#")):
                    continue
                target = (idx.parent / m.split("#", 1)[0]).resolve()
                if target.exists() and target.is_file():
                    non_link = [
                        strip_md_inline(c)
                        for c in cells
                        if not link_re.search(c) and not set(c) <= {"-", ":"}
                    ]
                    summaries[target] = " - ".join(non_link[:2]) if non_link else target.stem
    return summaries


def cmd_search(args: argparse.Namespace) -> int:
    if args.limit <= 0:
        print("--limit must be a positive integer.", file=sys.stderr)
        return 1
    terms = [t.lower() for t in re.split(r"[\s,/]+", args.query.strip()) if t]
    if not terms:
        print("Provide a non-empty search query.", file=sys.stderr)
        return 1

    summaries = parse_index_summaries()
    search_root = (LIBRARY_DIR / args.cluster) if args.cluster else LIBRARY_DIR
    if not search_root.exists():
        print(f"Cluster not found: {args.cluster}", file=sys.stderr)
        return 1

    hits: list[tuple[int, Path, str, str]] = []
    for path in sorted(search_root.rglob("*")):
        if not path.is_file() or path.name == "INDEX.md":
            continue
        if any(part in IGNORED_DIRS for part in path.parts):
            continue
        if path.suffix.lower() not in {".md", ".yaml", ".yml", ".py", ".txt"}:
            continue

        rel = path.relative_to(ROOT).as_posix()
        rel_low = rel.lower()
        summary = summaries.get(path.resolve(), "")
        summary_low = summary.lower()
        try:
            body = path.read_text(encoding="utf-8", errors="ignore")
        except OSError:
            continue
        body_low = body.lower()

        score = 0
        matched_terms = 0
        first_line = ""
        for term in terms:
            t_score = 0
            if term in rel_low:
                t_score += 12
            if term in summary_low:
                t_score += 8
            cnt = body_low.count(term)
            if cnt > 0:
                t_score += min(cnt, 10) * 2
            if t_score > 0:
                matched_terms += 1
                score += t_score

        if score == 0:
            continue
        if matched_terms == len(terms):
            score += 15 * len(terms)

        for line in body.splitlines():
            s = line.strip()
            if not s or s.startswith("---"):
                continue
            if any(t in s.lower() for t in terms):
                first_line = s[:140]
                break
        hits.append((score, path, summary, first_line))

    hits.sort(key=lambda x: (-x[0], str(x[1])))
    shown = hits[: args.limit]
    print(f"Root: {ROOT}")
    print(f"Search '{args.query}' -> {len(hits)} match(es), showing top {len(shown)}:")
    for score, path, summary, snippet in shown:
        rel = path.relative_to(ROOT).as_posix()
        print(f"  [{score:3d}] {rel}")
        if summary:
            print(f"        index  : {summary[:140]}")
        if snippet:
            print(f"        snippet: {snippet}")
    return 0


def ensure_cluster_index(cluster: str, cluster_summary: str | None) -> Path:
    cluster_dir = LIBRARY_DIR / cluster
    cluster_dir.mkdir(parents=True, exist_ok=True)
    cluster_idx = cluster_dir / "INDEX.md"
    if not cluster_idx.exists():
        cluster_idx.write_text(
            f"# Cluster Index: `{cluster}` (`library/{cluster}/INDEX.md`)\n\n"
            f"| Entry | Summary | File |\n"
            f"|---|---|---|\n",
            encoding="utf-8",
        )
    master_idx = LIBRARY_DIR / "INDEX.md"
    master_text = master_idx.read_text(encoding="utf-8")
    rel_link = f"{cluster}/INDEX.md"
    if f"({rel_link})" not in master_text:
        desc = cluster_summary or f"Entries for `{cluster}`."
        row = f"| `{cluster}` | [{rel_link}]({rel_link}) | {desc} |\n"
        if not master_text.endswith("\n"):
            master_text += "\n"
        master_idx.write_text(master_text + row, encoding="utf-8")
    return cluster_idx


def upsert_index_row(index_file: Path, title: str, summary: str, rel_target: str) -> None:
    text = index_file.read_text(encoding="utf-8")
    safe_title = title.replace("|", "/")
    safe_summary = summary.replace("|", "/").replace("\n", " ").strip()
    new_row = f"| {safe_title} | {safe_summary} | [{rel_target}]({rel_target}) |"
    lines = text.splitlines()
    replaced = False
    for i, line in enumerate(lines):
        if f"({rel_target})" in line and line.lstrip().startswith("|"):
            lines[i] = new_row
            replaced = True
            break
    if not replaced:
        lines.append(new_row)
    index_file.write_text("\n".join(lines) + "\n", encoding="utf-8")


def cmd_add(args: argparse.Namespace) -> int:
    cluster = args.cluster.strip().lower()
    if not CLUSTER_RE.match(cluster) or cluster in FORBIDDEN_CLUSTERS:
        print(
            f"Invalid cluster '{cluster}'. Use lowercase [a-z0-9-] inside library/ "
            f"(active/, scripts/, and AGENTS.md are outside the catalog add scope).",
            file=sys.stderr,
        )
        return 1

    slug = args.slug.strip().lower()
    if not SLUG_RE.match(slug):
        print(f"Invalid slug '{slug}'. Use lowercase [a-z0-9-] with an optional extension.", file=sys.stderr)
        return 1
    filename = slug if "." in slug else f"{slug}.md"

    if args.file and args.stdin:
        print("Choose either --file or --stdin, not both.", file=sys.stderr)
        return 1
    if args.file:
        src_path = Path(args.file)
        if not src_path.is_file():
            print(f"Source file not found: {src_path}", file=sys.stderr)
            return 1
        content = src_path.read_text(encoding="utf-8")
    elif args.stdin:
        content = sys.stdin.read()
    else:
        print("Provide content via --file <path> or --stdin.", file=sys.stderr)
        return 1

    if not content.strip():
        print("Refusing to add empty content.", file=sys.stderr)
        return 1

    if args.push and not args.no_pull and get_upstream() is not None:
        ok, msg = git_pull_rebase()
        if not ok:
            print(f"git pull --rebase failed before add:\n{msg}", file=sys.stderr)
            return 1

    target_dir = LIBRARY_DIR / cluster
    target_file = target_dir / filename
    if target_file.exists() and not args.update:
        print(
            f"Target already exists: {target_file.relative_to(ROOT)} (pass --update to overwrite).",
            file=sys.stderr,
        )
        return 1

    # Snapshot full pre-edit state BEFORE touching disk (clean rollback even on brand-new clusters)
    master_idx = LIBRARY_DIR / "INDEX.md"
    cluster_idx_path = target_dir / "INDEX.md"
    cluster_dir_existed = target_dir.exists()
    cluster_idx_existed = cluster_idx_path.exists()
    prev_master_idx = master_idx.read_text(encoding="utf-8")
    prev_cluster_idx = cluster_idx_path.read_text(encoding="utf-8") if cluster_idx_existed else None
    prev_target = target_file.read_text(encoding="utf-8") if target_file.exists() else None

    try:
        cluster_idx = ensure_cluster_index(cluster, args.cluster_summary)
        target_file.write_text(content if content.endswith("\n") else content + "\n", encoding="utf-8")
        title = args.title or Path(filename).stem.replace("-", " ").title()
        upsert_index_row(cluster_idx, title, args.summary, filename)

        lint = run([sys.executable, str(SCRIPTS_DIR / "lint.py")], check=False)
        if lint.returncode != 0:
            raise RuntimeError(f"Lint failed (rolled back):\n{lint.stdout}{lint.stderr}")
    except Exception as exc:
        if prev_target is None:
            target_file.unlink(missing_ok=True)
        else:
            target_file.write_text(prev_target, encoding="utf-8")
        if not cluster_idx_existed:
            cluster_idx_path.unlink(missing_ok=True)
        elif prev_cluster_idx is not None:
            cluster_idx_path.write_text(prev_cluster_idx, encoding="utf-8")
        if not cluster_dir_existed and target_dir.exists():
            try:
                target_dir.rmdir()
            except OSError:
                pass
        master_idx.write_text(prev_master_idx, encoding="utf-8")
        print(str(exc), file=sys.stderr)
        return 1

    rel_written = target_file.relative_to(ROOT).as_posix()
    print(f"Added and linted: {rel_written}")

    if not args.no_commit and (ROOT / ".git").exists():
        action = "update" if prev_target is not None else "add"
        run(["git", "add", str(target_file), str(cluster_idx_path), str(master_idx)])
        diff = run(["git", "diff", "--cached", "--quiet"], check=False)
        if diff.returncode != 0:
            msg = f"catalog({cluster}): {action} {Path(filename).stem}"
            commit = run(["git", "commit", "-m", msg], check=False)
            if commit.returncode != 0:
                print(
                    f"WARNING: files staged, but git commit failed:\n{(commit.stderr or commit.stdout).strip()}",
                    file=sys.stderr,
                )
                return 2
            print(f"Committed: {msg}")
        else:
            print("No git diff to commit.")

        if args.push:
            upstream = get_upstream()
            if upstream is None:
                print("WARNING: --push requested, but no git upstream is configured.", file=sys.stderr)
                return 2
            remote, branch = upstream
            push = run(["git", "push", remote, branch], check=False)
            if push.returncode != 0:
                ok, _ = git_pull_rebase()
                if ok:
                    push = run(["git", "push", remote, branch], check=False)
                if push.returncode != 0:
                    print(f"WARNING: committed locally, push failed:\n{push.stderr}", file=sys.stderr)
                    return 2
            print(f"Pushed to {remote}/{branch}.")

    return 0


def cmd_sync(args: argparse.Namespace) -> int:
    if not args.no_pull and get_upstream() is not None:
        ok, msg = git_pull_rebase()
        print(f"Git pull: {msg}")
        if not ok:
            return 1

    lint = run([sys.executable, str(SCRIPTS_DIR / "lint.py")], check=False, capture=False)
    if lint.returncode != 0:
        return lint.returncode

    sync_cmd = [sys.executable, str(SCRIPTS_DIR / "sync.py")]
    if not args.dry_run:
        sync_cmd.append("--apply")
    if args.backup:
        sync_cmd.append("--backup")
    if args.install_cli:
        sync_cmd.append("--install-cli")
    if args.target:
        sync_cmd += ["--target", str(args.target)]
    if args.also:
        sync_cmd += ["--also", *[str(p) for p in args.also]]

    res = run(sync_cmd, check=False, capture=False)
    return res.returncode


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(prog="catalog", description="CLI for agent-catalog")
    sub = p.add_subparsers(dest="command", required=True)

    sub.add_parser("status", help="Show repo, lint, and symlink status").set_defaults(func=cmd_status)
    sub.add_parser("path", help="Print absolute path to catalog root").set_defaults(func=cmd_path)
    sub.add_parser("lint", help="Run catalog linter").set_defaults(func=cmd_lint)

    p_list = sub.add_parser("list", help="Print master INDEX.md or cluster INDEX.md")
    p_list.add_argument("cluster", nargs="?", help="Optional cluster name (e.g. design, research)")
    p_list.set_defaults(func=cmd_list)

    p_search = sub.add_parser("search", help="Ranked keyword search across library/")
    p_search.add_argument("query", help="Search keywords")
    p_search.add_argument("--cluster", help="Restrict search to one cluster")
    p_search.add_argument("--limit", type=int, default=10, help="Max results (default: 10)")
    p_search.set_defaults(func=cmd_search)

    p_add = sub.add_parser("add", help="Add or update a library entry with auto-indexing and lint")
    p_add.add_argument("--cluster", required=True, help="Target cluster under library/ (e.g. design, notes, inbox)")
    p_add.add_argument("--slug", required=True, help="Lowercase filename slug (e.g. tufte-checklist or palette.yaml)")
    p_add.add_argument("--summary", required=True, help="One-line summary for INDEX.md")
    p_add.add_argument("--title", help="Display title in INDEX.md (default: derived from slug)")
    p_add.add_argument("--cluster-summary", help="Cluster description if creating a new cluster")
    p_add.add_argument("--file", help="Path to source file to copy into library/")
    p_add.add_argument("--stdin", action="store_true", help="Read entry content from stdin")
    p_add.add_argument("--update", action="store_true", help="Allow overwriting an existing library file")
    p_add.add_argument("--no-pull", action="store_true", help="Skip pre-add git pull --rebase when --push is set")
    p_add.add_argument("--no-commit", action="store_true", help="Write and lint without git commit")
    p_add.add_argument("--push", action="store_true", help="Push commit to configured git upstream")
    p_add.set_defaults(func=cmd_add)

    p_sync = sub.add_parser("sync", help="Pull upstream, lint, and update active/ symlinks")
    p_sync.add_argument("--dry-run", action="store_true", help="Preview symlink changes without modifying disk")
    p_sync.add_argument("--no-pull", action="store_true", help="Skip git pull")
    p_sync.add_argument("--backup", action="store_true", help="Backup conflicting non-symlink directories")
    p_sync.add_argument("--install-cli", action="store_true", help="Ensure ~/.local/bin/catalog symlink exists")
    p_sync.add_argument("--target", type=Path, help="Override primary skills dir")
    p_sync.add_argument("--also", type=Path, nargs="*", help="Extra skills dirs")
    p_sync.set_defaults(func=cmd_sync)

    return p


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
