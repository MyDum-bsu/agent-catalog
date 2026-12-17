#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = []
# ///
"""Smoke tests for skill-conductor scripts.

Run python3 scripts/test_smoke.py offline with Python, PyYAML and Node.js.

Tests verify the most critical scripts execute successfully on a known-good
skill, fail loudly on a known-bad skill, and produce expected output shapes.

This is not a full unit test suite — it's a fast safety net so we don't ship
broken scripts. Real behavior is verified by Mode 3 VALIDATE on real skills.
"""

import json
import subprocess
import sys
import tempfile
from pathlib import Path
from unittest import TestCase


SKILL_DIR = Path(__file__).resolve().parent.parent
SCRIPTS_DIR = SKILL_DIR / "scripts"
VIEWER_DIR = SKILL_DIR / "eval-viewer"
RESULTS = []


def run(label: str, fn) -> None:
    """Run a test, print pass/fail, accumulate failures."""
    try:
        fn()
        RESULTS.append((label, True, None))
        print(f"  ✓ {label}")
    except AssertionError as e:
        RESULTS.append((label, False, str(e)))
        print(f"  ✗ {label}: {e}")
    except Exception as e:
        RESULTS.append((label, False, f"{type(e).__name__}: {e}"))
        print(f"  ✗ {label}: {type(e).__name__}: {e}")


def make_good_skill(tmp: Path) -> Path:
    """Create a minimally valid skill folder for tests."""
    skill = tmp / "test-good-skill"
    skill.mkdir()
    (skill / "SKILL.md").write_text(
        "---\n"
        "name: test-good-skill\n"
        "description: A test skill for smoke testing. Use when running smoke tests.\n"
        "---\n\n"
        "# Test Good Skill\n\n"
        "This is a test skill. It exists only for smoke tests.\n\n"
        "## Usage\n\n"
        "Do not use in production.\n"
    )
    return skill


def make_bad_skill(tmp: Path) -> Path:
    """Skill with multiple violations (no frontmatter, wrong name)."""
    skill = tmp / "BadSkill_Name"  # wrong case + underscore
    skill.mkdir()
    (skill / "SKILL.md").write_text("# No frontmatter here\n")
    return skill


def check_cli(script, *args, error=None):
    result = subprocess.run(
        [sys.executable, "-B", script, *args], capture_output=True, text=True, timeout=30,
    )
    output = result.stdout + result.stderr
    if error is None:
        assert result.returncode == 0, output
    else:
        assert result.returncode != 0, f"{script.name} accepted invalid input"
        assert error in output, output


# --- utils.parse_skill_md ---

def test_parse_good():
    sys.path.insert(0, str(SCRIPTS_DIR))
    try:
        import utils
        with tempfile.TemporaryDirectory() as tmp:
            skill = make_good_skill(Path(tmp))
            name, desc, content = utils.parse_skill_md(skill)
            assert name == "test-good-skill", f"name: {name}"
            assert "smoke testing" in desc, f"desc: {desc}"
            assert "# Test Good Skill" in content
    finally:
        sys.path.pop(0)


def test_parse_no_frontmatter_raises():
    sys.path.insert(0, str(SCRIPTS_DIR))
    try:
        import utils
        with tempfile.TemporaryDirectory() as tmp:
            skill = make_bad_skill(Path(tmp))
            try:
                utils.parse_skill_md(skill)
                raise AssertionError("expected ValueError on missing frontmatter")
            except ValueError:
                pass
    finally:
        sys.path.pop(0)


# --- eval_skill.py ---

def test_eval_skill_good_passes():
    with tempfile.TemporaryDirectory() as tmp:
        skill = make_good_skill(Path(tmp))
        result = subprocess.run(
            [sys.executable, str(SCRIPTS_DIR / "eval_skill.py"), str(skill)],
            capture_output=True, text=True, timeout=30,
        )
        assert result.returncode == 0, f"exit {result.returncode}: {result.stderr}"
        assert " 0 failed " in result.stdout, result.stdout


def test_eval_skill_bad_fails():
    with tempfile.TemporaryDirectory() as tmp:
        skill = make_bad_skill(Path(tmp))
        result = subprocess.run(
            [sys.executable, str(SCRIPTS_DIR / "eval_skill.py"), str(skill)],
            capture_output=True, text=True, timeout=30,
        )
        assert result.returncode != 0, "validator accepted a skill without frontmatter"
        assert "No YAML frontmatter" in result.stdout, result.stdout + result.stderr


# --- quick_validate.py ---

def test_quick_validate_good_passes():
    with tempfile.TemporaryDirectory() as tmp:
        skill = make_good_skill(Path(tmp))
        result = subprocess.run(
            [sys.executable, str(SCRIPTS_DIR / "quick_validate.py"), str(skill)],
            capture_output=True, text=True, timeout=15,
        )
        assert result.returncode == 0, f"exit {result.returncode}: {result.stderr[:300]}"


def test_quick_validate_bad_fails():
    with tempfile.TemporaryDirectory() as tmp:
        skill = make_bad_skill(Path(tmp))
        result = subprocess.run(
            [sys.executable, str(SCRIPTS_DIR / "quick_validate.py"), str(skill)],
            capture_output=True, text=True, timeout=15,
        )
        assert result.returncode != 0, "expected non-zero exit on bad skill"


# --- init_skill.py ---

def test_init_skill_creates_structure():
    with tempfile.TemporaryDirectory() as tmp:
        result = subprocess.run(
            [sys.executable, str(SCRIPTS_DIR / "init_skill.py"),
             "smoke-init-test", "--path", tmp],
            capture_output=True, text=True, timeout=15,
        )
        assert result.returncode == 0, f"exit {result.returncode}: {result.stderr}"
        created = Path(tmp) / "smoke-init-test"
        assert created.exists(), f"skill dir not created at {created}"
        assert (created / "SKILL.md").exists(), "SKILL.md not created"
        # frontmatter should be valid
        content = (created / "SKILL.md").read_text()
        assert content.startswith("---"), "frontmatter missing"
        assert "name: smoke-init-test" in content, "name not set"


# --- package_skill.py ---

def test_package_skill_creates_zip():
    with tempfile.TemporaryDirectory() as tmp:
        skill = make_good_skill(Path(tmp))
        out_dir = Path(tmp) / "dist"
        out_dir.mkdir()
        check_cli(SCRIPTS_DIR / "package_skill.py", skill, out_dir)
        produced = list(out_dir.glob("*.skill"))
        assert len(produced) == 1, f"expected 1 .skill file, got {len(produced)}: {produced}"
        # .skill should be a valid zip
        import zipfile
        assert zipfile.is_zipfile(produced[0]), f"{produced[0]} is not a zip"


def test_package_rejects_unsafe_inputs():
    script = SCRIPTS_DIR / "package_skill.py"
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        skill = make_good_skill(root)
        archive = root / f"{skill.name}.skill"
        alias = root / "alias"
        alias.symlink_to(skill, target_is_directory=True)
        check_cli(script, alias, root, error="linked skill directory")
        link = skill / "link.md"
        for create_link in (link.symlink_to, link.hardlink_to):
            create_link(skill / "SKILL.md")
            check_cli(script, skill, root, error="unlinked regular package files")
            link.unlink()
        hidden = skill / ".env"
        hidden.touch()
        check_cli(script, skill, root, error="Remove hidden files")
        hidden.unlink()
        assert not list(root.glob("*.skill"))
        archive.write_bytes(b"original")
        check_cli(script, skill, root, error="Error creating .skill file")
        assert archive.read_bytes() == b"original"


def test_static_review():
    script = VIEWER_DIR / "generate_review.py"
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        workspace = root / "runs"
        outputs = workspace / "example" / "outputs"
        outputs.mkdir(parents=True)
        source = outputs / "note.md"
        source.write_text("Literal </script> in a review")
        report = root / "review.html"
        link = outputs / "link.md"
        for create_link in (link.symlink_to, link.hardlink_to):
            create_link(source)
            check_cli(script, workspace, "--static", report, error="unlinked regular files")
            assert not report.exists()
            link.unlink()
        check_cli(script, workspace, "--static", report)
        page = report.read_text()
        assert r"Literal \u003c/script> in a review" in page and page.count("</script>") == 1
        source.write_text("A different review")
        check_cli(script, workspace, "--static", report, error="FileExistsError")
        assert report.read_text() == page


def test_viewer_tooltip():
    # Execute the template's actual renderer with only its two DOM targets.
    template = (VIEWER_DIR / "viewer.html").read_text()
    renderer = template[template.index("function escapeHtml("):template.rindex("init();")]
    sample = {
        "eval_id": 1, "configuration": "sample", "run_number": '2 "A"',
        "expectations": [{"text": "Label", "passed": True, "evidence": """Matched "x" & 'y' <z>"""}],
    }
    program = """
        const table = {}, tabs = {style: {}};
        const document = {getElementById: id => id === "benchmark-content" ? table : tabs};
        const EMBEDDED_DATA = JSON.parse(process.argv[2]);
    """ + renderer + "\nrenderBenchmark(); process.stdout.write(table.innerHTML);"
    result = subprocess.run(
        ["node", "-", json.dumps({"benchmark": {"runs": [sample]}})],
        input=program, capture_output=True, text=True, timeout=15,
    )
    assert result.returncode == 0, result.stderr
    assert '<td>2 &quot;A&quot;</td>' in result.stdout, "unescaped run number"
    title = 'title="Run 2 &quot;A&quot;: Matched &quot;x&quot; &amp; &#39;y&#39; &lt;z&gt;"'
    assert title in result.stdout, "incorrect escaping in the assertion tooltip"


def test_recorded_scores():
    from improve_description import classify_failures
    from run_eval import summarize

    labels = {"hit": True, "miss": True, "false alarm": False, "quiet": False}
    cases = [{"query": q, "should_trigger": label} for q, label in labels.items()]
    observed = {"hit": [True, False], "miss": [False], "false alarm": [False, True], "quiet": [False]}
    scored = summarize("demo", "Test", cases, observed)
    assert scored["summary"] == {"total": 4, "passed": 2, "failed": 2}
    misses, false_alarms = classify_failures(scored)
    assert [r["query"] for r in misses] == ["miss"]
    assert [r["query"] for r in false_alarms] == ["false alarm"]
    for invalid in ({}, {**observed, "hit": []}, {**observed, "hit": [1]}):
        with TestCase().assertRaises(ValueError):
            summarize("demo", "Test", cases, invalid)
    with TestCase().assertRaises(KeyError):
        classify_failures({"results": [{"should_trigger": True}]})


def test_holdout_split():
    from run_loop import split_eval_set

    cases = [{"query": str(i), "should_trigger": i % 2 == 0} for i in range(8)]
    train, test = split_eval_set(cases, 0.25)
    assert (train, test) == split_eval_set(cases, 0.25)
    assert (len(train), len(test)) == (6, 2)
    assert {r["query"] for r in train + test} == {str(i) for i in range(8)}
    for group in (train, test):
        assert {r["should_trigger"] for r in group} == {True, False}
    for sample, fraction in ((cases, 0), (cases, 1), (cases[:3], 0.5)):
        with TestCase().assertRaises(ValueError):
            split_eval_set(sample, fraction)


def test_empty_history():
    from generate_report import generate_html

    page = generate_html({"history": []})
    assert "<tbody>" in page and '<tr class="best-row">' not in page


# --- aggregate_benchmark.py (smoke: --help works) ---

def test_aggregate_benchmark_help():
    result = subprocess.run(
        [sys.executable, str(SCRIPTS_DIR / "aggregate_benchmark.py"), "--help"],
        capture_output=True, text=True, timeout=15,
    )
    assert result.returncode == 0, f"--help failed: {result.stderr}"
    assert "skill" in result.stdout.lower() or "benchmark" in result.stdout.lower()


# --- run all ---

def main():
    print("\nskill-conductor smoke tests\n" + "─" * 32)

    print("\nutils.parse_skill_md:")
    run("parses good skill", test_parse_good)
    run("raises on bad frontmatter", test_parse_no_frontmatter_raises)

    print("\neval_skill.py:")
    run("good skill passes", test_eval_skill_good_passes)
    run("bad skill fails", test_eval_skill_bad_fails)

    print("\nquick_validate.py:")
    run("good skill passes", test_quick_validate_good_passes)
    run("bad skill fails", test_quick_validate_bad_fails)

    print("\ninit_skill.py:")
    run("creates skill structure", test_init_skill_creates_structure)

    print("\npackage_skill.py:")
    run("creates valid .skill zip", test_package_skill_creates_zip)
    run("rejects links, hidden inputs and existing archives", test_package_rejects_unsafe_inputs)

    print("\nOffline review:")
    run("preserves script delimiters as data and rejects links and overwrites", test_static_review)
    run("escapes run numbers and quoted evidence in benchmark titles", test_viewer_tooltip)
    run("scores observations and classifies missed and false triggers", test_recorded_scores)
    run("splits both classes reproducibly and rejects invalid holdouts", test_holdout_split)
    run("renders an empty history", test_empty_history)

    print("\naggregate_benchmark.py:")
    run("--help works", test_aggregate_benchmark_help)

    passed = sum(1 for _, ok, _ in RESULTS if ok)
    total = len(RESULTS)
    print(f"\n{'─' * 32}\n{passed}/{total} passed")

    if passed != total:
        print("\nfailures:")
        for label, ok, err in RESULTS:
            if not ok:
                print(f"  - {label}: {err}")
        sys.exit(1)


if __name__ == "__main__":
    sys.dont_write_bytecode = True
    main()
