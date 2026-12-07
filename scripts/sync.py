#!/usr/bin/env python3
"""Safe cross-machine symlink sync for agent-catalog active/ skills and CLI.

Defaults to dry-run mode (never modifies disk unless --apply is passed).
Never overwrites non-symlink directories unless --backup is passed.
Automatically prunes stale symlinks in target dirs that pointed into active/.
"""

from __future__ import annotations

import argparse
import shutil
import sys
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
ACTIVE_DIR = (ROOT / "active").resolve()
CLI_SCRIPT = (ROOT / "scripts" / "catalog.py").resolve()


def discover_active_skills() -> list[Path]:
    if not ACTIVE_DIR.exists():
        return []
    return sorted(
        p for p in ACTIVE_DIR.iterdir()
        if p.is_dir() and (p / "SKILL.md").exists()
    )


def inspect_target(target_dir: Path, skills: list[Path]) -> list[tuple[str, Path | None, Path, str]]:
    plan: list[tuple[str, Path | None, Path, str]] = []
    active_names = {s.name for s in skills}

    for src in skills:
        dst = target_dir / src.name
        if dst.is_symlink():
            if dst.resolve() == src.resolve():
                plan.append((src.name, src, dst, "OK"))
            else:
                plan.append((src.name, src, dst, f"RELINK (currently -> {dst.readlink()})"))
        elif dst.exists():
            plan.append((src.name, src, dst, "CONFLICT (non-symlink path exists)"))
        else:
            plan.append((src.name, src, dst, "CREATE"))

    # Detect stale symlinks pointing into our active/ directory for removed/renamed skills
    if target_dir.exists():
        for entry in sorted(target_dir.iterdir()):
            if entry.name in active_names or not entry.is_symlink():
                continue
            try:
                raw_target = entry.readlink()
                resolved_target = (entry.parent / raw_target).resolve() if not raw_target.is_absolute() else raw_target.resolve()
            except OSError:
                continue
            if resolved_target.is_relative_to(ACTIVE_DIR) and not resolved_target.exists():
                plan.append((entry.name, None, entry, f"PRUNE (stale -> {raw_target})"))

    return plan


def sync_cli(bin_dir: Path, *, apply: bool, status_only: bool) -> bool:
    dst = bin_dir / "catalog"
    if dst.is_symlink() and dst.resolve() == CLI_SCRIPT:
        state = "OK"
    elif dst.is_symlink():
        state = f"RELINK (currently -> {dst.readlink()})"
    elif dst.exists():
        state = "CONFLICT (non-symlink file exists)"
    else:
        state = "CREATE"

    print(f"\nCLI target: {bin_dir}")
    print(f"  {'catalog':24s} -> {state}")
    if not apply or status_only or state == "OK":
        return not state.startswith("CONFLICT")
    if state.startswith("CONFLICT"):
        print(f"    SKIPPED (remove or move {dst} manually)")
        return False
    bin_dir.mkdir(parents=True, exist_ok=True)
    if dst.is_symlink():
        dst.unlink()
    dst.symlink_to(CLI_SCRIPT)
    print(f"    LINKED -> {CLI_SCRIPT}")
    return True


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Symlink agent-catalog/active/* into ~/.agents/skills/ safely."
    )
    parser.add_argument(
        "--target",
        type=Path,
        default=Path.home() / ".agents" / "skills",
        help="Primary skills directory (default: ~/.agents/skills)",
    )
    parser.add_argument(
        "--also",
        type=Path,
        nargs="*",
        default=[],
        help="Extra agent skill dirs (e.g. ~/.claude/skills ~/.codex/skills)",
    )
    parser.add_argument(
        "--install-cli",
        action="store_true",
        help="Also symlink scripts/catalog.py to <bin-dir>/catalog.",
    )
    parser.add_argument(
        "--bin-dir",
        type=Path,
        default=Path.home() / ".local" / "bin",
        help="Directory for the catalog CLI symlink (default: ~/.local/bin)",
    )
    parser.add_argument(
        "--apply",
        action="store_true",
        help="Apply symlink changes (without this flag, runs in dry-run mode).",
    )
    parser.add_argument(
        "--status",
        action="store_true",
        help="Print current symlink status only and exit.",
    )
    parser.add_argument(
        "--backup",
        action="store_true",
        help="Move conflicting non-symlink directories to a timestamped backup folder before linking.",
    )
    args = parser.parse_args()

    skills = discover_active_skills()
    targets = [args.target.expanduser()] + [p.expanduser() for p in args.also]
    mode = "STATUS" if args.status else ("APPLY" if args.apply else "DRY-RUN")

    print(f"agent-catalog sync [{mode}] — {len(skills)} active skill(s) from {ACTIVE_DIR}")
    had_conflict = False

    for target_dir in targets:
        print(f"\nTarget: {target_dir}")
        plan = inspect_target(target_dir, skills)
        if args.apply and not args.status:
            target_dir.mkdir(parents=True, exist_ok=True)

        for name, src, dst, state in plan:
            print(f"  {name:24s} -> {state}")
            if not args.apply or args.status or state == "OK":
                continue

            if state.startswith("PRUNE"):
                dst.unlink()
                print("    PRUNED")
            elif state.startswith("CONFLICT"):
                if not args.backup:
                    print(f"    SKIPPED (pass --backup to archive existing {dst})")
                    had_conflict = True
                    continue
                stamp = datetime.now().strftime("%Y%m%d-%H%M%S")
                backup_root = target_dir.parent / f"skills-backup-{stamp}"
                backup_root.mkdir(parents=True, exist_ok=True)
                archived = backup_root / dst.name
                shutil.move(str(dst), str(archived))
                print(f"    BACKED UP -> {archived}")
                assert src is not None
                dst.symlink_to(src.resolve())
                print(f"    LINKED -> {src.resolve()}")
            elif state.startswith("RELINK"):
                dst.unlink()
                assert src is not None
                dst.symlink_to(src.resolve())
                print(f"    RELINKED -> {src.resolve()}")
            elif state == "CREATE":
                assert src is not None
                dst.symlink_to(src.resolve())
                print(f"    LINKED -> {src.resolve()}")

    if args.install_cli:
        ok = sync_cli(args.bin_dir.expanduser(), apply=args.apply, status_only=args.status)
        if not ok:
            had_conflict = True

    if not args.apply and not args.status:
        print("\nDry-run only: no files were modified. Pass --apply to create symlinks.")
    return 1 if had_conflict else 0


if __name__ == "__main__":
    sys.exit(main())
