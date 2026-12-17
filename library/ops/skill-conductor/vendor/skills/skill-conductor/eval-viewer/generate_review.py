#!/usr/bin/env python3
"""Build an offline, static review from a prepared workspace of public examples."""

import argparse
import json
from pathlib import Path

# Files to exclude from output listings
METADATA_FILES = {"transcript.md", "user_notes.md", "metrics.json"}

# Extensions we render as inline text
TEXT_EXTENSIONS = {
    ".txt", ".md", ".json", ".csv", ".py", ".js", ".ts", ".tsx", ".jsx",
    ".yaml", ".yml", ".xml", ".html", ".css", ".sh", ".rb", ".go", ".rs",
    ".java", ".c", ".cpp", ".h", ".hpp", ".sql", ".r", ".toml",
}


def check_tree(root: Path) -> None:
    """Reject linked inputs and special files before reading local examples."""
    if root.is_symlink() or not root.is_dir():
        raise ValueError("Expected a local workspace directory")
    for p in root.rglob("*"):
        if p.is_symlink() or (not p.is_dir() and (not p.is_file() or p.stat().st_nlink != 1)):
            raise ValueError("Review inputs must be unlinked regular files")


def find_runs(workspace: Path) -> list[dict]:
    """Recursively find directories that contain an outputs/ subdirectory."""
    runs: list[dict] = []
    _find_runs_recursive(workspace, workspace, runs)
    runs.sort(key=lambda r: (r["eval_id"] if r["eval_id"] is not None else float("inf"), r["id"]))
    return runs


def _find_runs_recursive(root: Path, current: Path, runs: list[dict]) -> None:
    if not current.is_dir():
        return

    outputs_dir = current / "outputs"
    if outputs_dir.is_dir():
        run = build_run(root, current)
        if run:
            runs.append(run)
        return

    skip = {"node_modules", ".git", "__pycache__", "skill", "inputs"}
    for child in sorted(current.iterdir()):
        if child.is_dir() and child.name not in skip:
            _find_runs_recursive(root, child, runs)


def build_run(root: Path, run_dir: Path) -> dict | None:
    """Build a run dict with prompt, outputs, and grading data."""
    prompt = ""
    eval_id = None

    locations = [run_dir] if run_dir == root else [run_dir, run_dir.parent]

    # Try eval_metadata.json
    for candidate in [folder / "eval_metadata.json" for folder in locations]:
        if candidate.exists():
            try:
                metadata = json.loads(candidate.read_text())
                prompt = metadata.get("prompt", "")
                eval_id = metadata.get("eval_id")
            except (json.JSONDecodeError, OSError):
                pass
            if prompt:
                break

    if not prompt:
        prompt = "(No prompt found)"

    run_id = str(run_dir.relative_to(root)).replace("/", "-").replace("\\", "-")

    # Collect output files
    outputs_dir = run_dir / "outputs"
    output_files: list[dict] = []
    if outputs_dir.is_dir():
        for f in sorted(outputs_dir.iterdir()):
            if f.is_file() and f.name not in METADATA_FILES:
                output_files.append(embed_file(f))

    # Load grading if present
    grading = None
    for candidate in [folder / "grading.json" for folder in locations]:
        if candidate.exists():
            try:
                grading = json.loads(candidate.read_text())
            except (json.JSONDecodeError, OSError):
                pass
            if grading:
                break

    return {
        "id": run_id,
        "prompt": prompt,
        "eval_id": eval_id,
        "outputs": output_files,
        "grading": grading,
    }


def embed_file(path: Path) -> dict:
    """Render only public text in this catalog edition."""
    if path.suffix.lower() not in TEXT_EXTENSIONS or path.name.startswith("."):
        raise ValueError("Only reviewed, visible text files are supported")
    text = path.read_text(encoding="utf-8")
    if "\x00" in text:
        raise ValueError("Binary data is unsupported")
    return {"name": path.name, "type": "text", "content": text}


def load_previous_iteration(workspace: Path) -> dict[str, dict]:
    """Load previous iteration's feedback and outputs.

    Returns a map of run_id -> {"feedback": str, "outputs": list[dict]}.
    """
    result: dict[str, dict] = {}

    # Load feedback
    feedback_map: dict[str, str] = {}
    feedback_path = workspace / "feedback.json"
    if feedback_path.exists():
        try:
            data = json.loads(feedback_path.read_text())
            feedback_map = {
                r["run_id"]: r["feedback"]
                for r in data.get("reviews", [])
                if r.get("feedback", "").strip()
            }
        except (json.JSONDecodeError, OSError, KeyError):
            pass

    # Load runs (to get outputs)
    prev_runs = find_runs(workspace)
    for run in prev_runs:
        result[run["id"]] = {
            "feedback": feedback_map.get(run["id"], ""),
            "outputs": run.get("outputs", []),
        }

    # Also add feedback for run_ids that had feedback but no matching run
    for run_id, fb in feedback_map.items():
        if run_id not in result:
            result[run_id] = {"feedback": fb, "outputs": []}

    return result


def generate_html(
    runs: list[dict],
    skill_name: str,
    previous: dict[str, dict] | None = None,
    benchmark: dict | None = None,
) -> str:
    """Generate the complete standalone HTML page with embedded data."""
    template_path = Path(__file__).parent / "viewer.html"
    template = template_path.read_text()

    # Build previous_feedback and previous_outputs maps for the template
    previous_feedback: dict[str, str] = {}
    previous_outputs: dict[str, list[dict]] = {}
    if previous:
        for run_id, data in previous.items():
            if data.get("feedback"):
                previous_feedback[run_id] = data["feedback"]
            if data.get("outputs"):
                previous_outputs[run_id] = data["outputs"]

    embedded = {
        "skill_name": skill_name,
        "runs": runs,
        "previous_feedback": previous_feedback,
        "previous_outputs": previous_outputs,
    }
    if benchmark:
        embedded["benchmark"] = benchmark

    data_json = json.dumps(embedded, allow_nan=False).replace("<", "\\u003c")

    return template.replace("/*__EMBEDDED_DATA__*/", f"const EMBEDDED_DATA = {data_json};")


def main() -> None:
    parser = argparse.ArgumentParser(description="Generate a static, offline review")
    parser.add_argument("workspace", type=Path, help="Public, sanitized workspace")
    parser.add_argument("--skill-name", "-n", type=str, default=None, help="Skill name for header")
    parser.add_argument(
        "--previous-workspace", type=Path, default=None,
        help="Path to previous iteration's workspace (shows old outputs and feedback as context)",
    )
    parser.add_argument(
        "--benchmark", type=Path, default=None,
        help="Path to benchmark.json to show in the Benchmark tab",
    )
    parser.add_argument("--static", "-s", type=Path, required=True, help="New local HTML file")
    args = parser.parse_args()

    check_tree(args.workspace)
    workspace = args.workspace.resolve()
    runs = find_runs(workspace)
    if not runs or not any(run["outputs"] for run in runs):
        parser.error("No reviewable text outputs found")

    previous = None
    if args.previous_workspace:
        check_tree(args.previous_workspace)
        previous = load_previous_iteration(args.previous_workspace.resolve())

    benchmark = None
    if args.benchmark:
        if (args.benchmark.is_symlink() or not args.benchmark.is_file()
                or args.benchmark.stat().st_nlink != 1):
            parser.error("Expected a regular benchmark file")
        benchmark = json.loads(args.benchmark.read_text(encoding="utf-8"))

    skill_name = args.skill_name or workspace.name.removesuffix("-workspace")
    html = generate_html(runs, skill_name, previous, benchmark)
    with args.static.open("x", encoding="utf-8") as output:
        output.write(html)


if __name__ == "__main__":
    main()
