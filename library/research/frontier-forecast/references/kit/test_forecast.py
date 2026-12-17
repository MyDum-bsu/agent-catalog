import subprocess
import sys
import tempfile
import unittest
from copy import deepcopy
from pathlib import Path

from forecast import InputError, NoEvidence, backtest, evaluate, predict, read, score


def sample():
    archive = {
        "sources": {
            "early": {"title": "Fixture", "url": "https://example.invalid", "published": "2026-01-01"},
            "middle": {"title": "Fixture", "url": "https://example.invalid", "published": "2026-02-01"},
            "late": {"title": "Fixture", "url": "https://example.invalid", "published": "2026-04-01"},
        },
        "models": {
            "old": {"family": "A", "released": "2026-01-01"},
            "mid": {"family": "A", "released": "2026-02-01"},
            "next": {"family": "A", "released": "2026-04-01"},
        },
        "benchmarks": {
            "tools": {"label": "Exam", "setting": "with tools", "group": "general"},
            "plain": {"label": "Exam", "setting": "without tools", "group": "general"},
        },
        "observations": [
            {"model": m, "benchmark": b, "score": y, "source": s, "location": "Table"}
            for m, b, y, s in [
                ("old", "tools", 40, "early"), ("mid", "tools", 50, "middle"),
                ("old", "tools", 99, "late"), ("next", "tools", 90, "late"),
                ("mid", "plain", 3, "middle"),
            ]
        ],
    }
    brief = {"target": "next", "family": "A", "cutoff": "2026-03-31",
             "benchmarks": ["tools"], "seed": 10, "draws": 100}
    return archive, brief


class ForecastTests(unittest.TestCase):
    def test_future_edits_do_not_change_report_or_digest(self):
        archive, brief = sample()
        first = predict(archive, brief)
        archive["observations"][2]["score"] = 1
        archive["observations"][3]["score"] = 2
        archive["sources"]["late"]["title"] = "Future correction"
        self.assertEqual(predict(archive, brief), first)
        self.assertEqual(first["candidates"]["persistence"], [50.0])
        self.assertEqual(first["evidence"]["tools"]["own_steps"], [10])

    def test_options_keep_tool_variants_separate(self):
        archive, brief = sample()
        brief["benchmarks"] = ["plain"]
        result = predict(archive, brief)
        self.assertEqual(result["central"], [3.0])
        self.assertEqual(len(result["evidence"]["plain"]["rows"]), 1)

    def test_new_benchmark_requires_explicit_evidence(self):
        archive, brief = sample()
        archive["benchmarks"]["new"] = {"label": "New", "setting": "v1", "group": "general"}
        brief["benchmarks"] = ["new"]
        with self.assertRaisesRegex(NoEvidence, "new: no dated"):
            predict(archive, brief)
        brief["options"] = {"new": {"prior": {"score": 30, "source": "early", "location": "Prior"}}}
        result = predict(archive, brief)
        self.assertEqual(result["central"], [30.0])
        self.assertIsNone(result["simulation"]["contest_choice"])

    def test_late_prior_and_rival_fail(self):
        archive, brief = sample()
        brief["options"] = {"tools": {"prior": {"score": 30, "source": "late", "location": "Prior"}}}
        with self.assertRaisesRegex(InputError, "prior source unavailable"):
            predict(archive, brief)
        brief.pop("options")
        brief["rivals"] = [{"id": "r", "source": "late", "location": "Comment", "scores": {"tools": 70}}]
        with self.assertRaisesRegex(InputError, "source unavailable"):
            predict(archive, brief)

    def test_duplicate_measurement_and_postrelease_cutoff_fail(self):
        archive, brief = sample()
        archive["observations"].append(deepcopy(archive["observations"][0]))
        with self.assertRaisesRegex(InputError, "duplicate observation"):
            predict(archive, brief)
        archive["observations"].pop()
        brief["cutoff"] = "2026-04-01"
        with self.assertRaisesRegex(InputError, "pre-release cutoff"):
            predict(archive, brief)

    def test_mask_reports_missing_and_empty_result(self):
        result = score({"a": 10, "b": 20}, {"a": 12},
                       {"both": ["a", "b"], "missing": ["b"]})
        self.assertEqual(result["both"]["mae"], 2)
        self.assertEqual(result["both"]["missing"], ["b"])
        self.assertIsNone(result["missing"]["mae"])

    def test_exact_ties_and_reproducible_strict_win(self):
        archive, brief = sample()
        brief["rivals"] = [{"id": "r", "source": "middle", "location": "Comment",
                            "scores": {"tools": 60}}]
        report = predict(archive, brief)
        self.assertEqual(report, predict(archive, brief))
        actual = {"target": "next", "scores": {"tools": 55}, "provenance": {
            "tools": {"url": "https://example.invalid", "published": "2026-04-01", "location": "Table"}
        }}
        tied = evaluate(report, actual)["by_candidate"]["persistence"]["all"]
        self.assertEqual(tied["rank_among_rivals"], 1)
        self.assertFalse(tied["strict_win"])

    def test_backtest_never_uses_same_day_comparator(self):
        archive, _ = sample()
        fold = backtest(archive, ["next"])["folds"][0]
        row = fold["results"]["tools"]
        self.assertEqual(row["persistence"], 50)
        self.assertEqual(row["actual"], 90)
        self.assertEqual({r["source"] for r in row["history"]}, {"early", "middle"})

    def test_wrong_outcome_protocol_and_model_fail(self):
        archive, brief = sample()
        report = predict(archive, brief)
        actual = {"target": "different", "scores": {}, "provenance": {}}
        with self.assertRaisesRegex(InputError, "model differs"):
            evaluate(report, actual)
        actual.update(target="next", scores={"plain": 2}, provenance={
            "plain": {"url": "https://example.invalid", "published": "2026-04-01", "location": "Table"}
        })
        with self.assertRaisesRegex(InputError, "unknown benchmark IDs"):
            evaluate(report, actual)

    def test_allowlist_keeps_own_family_and_excludes_peer(self):
        archive, brief = sample()
        archive["models"]["peer"] = {"family": "B", "released": "2026-02-01"}
        archive["observations"].append({"model": "peer", "benchmark": "tools", "score": 25,
                                        "source": "middle", "location": "Table"})
        all_peers = predict(archive, brief)
        brief["peer_families"] = []
        own_only = predict(archive, brief)
        self.assertEqual({r["model"] for r in all_peers["evidence"]["tools"]["rows"]},
                         {"old", "mid", "peer"})
        self.assertEqual({r["model"] for r in own_only["evidence"]["tools"]["rows"]},
                         {"old", "mid"})

    def test_added_rival_does_not_mutate_frozen_report(self):
        archive, brief = sample()
        brief["cutoff"] = "2026-03-01"
        report = predict(archive, brief)
        fact = {"url": "https://example.invalid", "published": "2026-04-01", "location": "Table"}
        rival_source = fact | {"published": "2026-03-10", "location": "Comment"}
        actual = {"target": "next", "scores": {"tools": 55}, "provenance": {"tools": fact},
                  "submission_deadline": "2026-03-20", "additional_rivals": [
                      {"id": "late", "scores": {"tools": 55}, "provenance": rival_source}
                  ]}
        frozen = deepcopy(report)
        result = evaluate(report, actual)
        self.assertEqual(result["by_candidate"]["persistence"]["all"]["rank_among_rivals"], 2)
        self.assertEqual(report, frozen)
        rival_source["published"] = "2026-03-20"
        with self.assertRaisesRegex(InputError, "cannot verify a submission"):
            evaluate(report, actual)

    def test_persistence_only_scenario(self):
        archive, brief = sample()
        brief["weights"] = {"persistence": 1}
        sim = predict(archive, brief)["simulation"]
        self.assertEqual(sim["scenario_counts"], {"persistence": 100})

    def test_fable_cli_reproduces_candidate(self):
        root = Path(__file__).resolve().parent
        with tempfile.TemporaryDirectory() as tmp:
            output = Path(tmp) / "forecast.json"
            subprocess.run([sys.executable, "forecast.py", "predict", "data/archive.json",
                            "data/fable_replay.json", "-o", str(output)], cwd=root, check=True)
            self.assertEqual(read(output)["candidates"]["asymmetric"],
                             [66.2, 60.5, 64.5, 49.4, 73.5, 73.5, 88.0, 91.8])


if __name__ == "__main__":
    unittest.main()
