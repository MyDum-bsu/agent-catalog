"""Independent, exact arithmetic for historical folds and the contest ledger."""
import argparse
import json
import re
import subprocess
from collections import defaultdict
from datetime import date, timedelta
from fractions import Fraction as F
from pathlib import Path
from statistics import mean, median

ROOT = Path(__file__).resolve().parent


def read(name):
    return json.loads((ROOT / name).read_text(encoding="utf-8"))


def frac(value):
    return F(str(value))


def tenth(value):
    return F((10 * value + F(1, 2)) // 1, 10)


def same(approx, exact, label):
    if approx is None or abs(frac(approx) - exact) > F(1, 10**10):
        raise AssertionError(f"{label}: {approx} differs from {exact}")


def verify_pdf(ledger, path):
    pdf = subprocess.run(["pdftotext", "-layout", str(path), "-"], check=True,
                         capture_output=True, text=True).stdout
    present = set(re.findall(r"\d+(?:[.,]\d+)?", pdf))
    missing = [entry["id"] for entry in ledger["values"] if entry["rendered"] not in present]
    assert not missing, f"missing values in PDF: {missing}"
    lines = {" ".join(line.split()) for line in pdf.splitlines()}
    generated = (ROOT / "numbers.tex").read_text(encoding="utf-8")
    rows = [line for line in generated.splitlines() if " & " in line]
    for row in rows:
        expected = " ".join(row[:-2].replace(" & ", " ").replace("{,}", ",")
                            .replace("---", "—").split())
        assert expected in lines, f"missing table row in PDF: {expected}"
    print(f"Verified {len(ledger['values'])} displayed values and {len(rows)} table rows in the PDF.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pdf", type=Path, help="also compare the generated numbers to the PDF")
    args = parser.parse_args()
    archive = read("data/archive.json")
    brief = read("data/fable_replay.json")
    ledger = read("ledger.json")
    models, sources, observations = (archive[k] for k in ("models", "sources", "observations"))
    expected = defaultdict(list)
    cell_count, missing_count = 0, 0
    for fold in ledger["backtest"]["folds"]:
        target = fold["target"]
        release = models[target]["released"]
        cutoff = (date.fromisoformat(release) - timedelta(days=1)).isoformat()
        assert fold["cutoff"] == cutoff
        family = models[target]["family"]
        fold_errors = defaultdict(list)
        truth = {r["benchmark"]: r for r in observations if r["model"] == target
                 and sources[r["source"]]["published"] == release}
        assert set(truth) == set(fold["results"]) | set(fold["unscored"])
        for key, row in truth.items():
            eligible = defaultdict(list)
            for history in observations:
                name = history["model"]
                if (name != target and history["benchmark"] == key
                        and max(sources[history["source"]]["published"],
                                models[name]["released"]) <= cutoff):
                    eligible[name].append(history)
            if not eligible:
                assert key in fold["unscored"]
                missing_count += 1
                continue
            cell_count += 1
            actual = frac(row["score"])
            result = fold["results"][key]
            assert result["source"] == row["source"]
            same(result["actual"], actual, f"{target}/{key}/actual")
            selected = {name: max(rows, key=lambda r: sources[r["source"]]["published"])
                        for name, rows in eligible.items()}
            assert {r["model"]: r for r in result["history"]} == selected
            families = defaultdict(list)
            for name in sorted(selected, key=lambda m: (models[m]["released"], m)):
                families[models[name]["family"]].append(frac(selected[name]["score"]))
            own = families.get(family, [])
            anchor = own[-1] if own else median([a[-1] for a in families.values()])
            steps = {name: [series[i] - series[i - 1] for i in range(1, len(series))]
                     for name, series in families.items()}
            own_steps = steps.get(family, [])
            other = [median(v) for name, v in steps.items() if name != family and v]
            if own:
                momentum = sum([median(own_steps)] * len(own_steps)) if own_steps else F(0)
                peer_term = 2 * median(other) if other else F(0)
                trend = min(F(100), max(F(0), anchor + (momentum + peer_term) / (len(own_steps) + 2)))
            else:
                trend = anchor
            for method, value in (("persistence", tenth(anchor)), ("trend", tenth(trend))):
                same(result[method], value, f"{target}/{key}/{method}")
                fold_errors[method].append(abs(actual - value))
        for method, errors in fold_errors.items():
            exact_mae = mean(errors)
            same(fold["mae"][method], exact_mae, f"{target}/{method}")
            expected[method].append((target, exact_mae))
    assert cell_count == ledger["backtest"]["n_cells"]
    assert missing_count == sum(len(f["unscored"]) for f in ledger["backtest"]["folds"])
    for method, per_release in expected.items():
        assert len(per_release) == ledger["backtest"]["n_releases"]
        same(ledger["backtest"]["release_macro_mae"][method],
             mean(v for _, v in per_release), method)
        same(ledger["macro_without_opus_5_and_55"][method],
             mean(v for m, v in per_release if m not in ("Opus 5", "Opus 5.5")), method)

    forecast, outcome = ledger["forecast"], ledger["outcome"]
    order = brief["benchmarks"]
    assert all(s["published"] <= brief["cutoff"] for s in forecast["sources"].values())
    assert all(r["model"] != brief["target"] for e in forecast["evidence"].values() for r in e["rows"])
    actual = {r["benchmark"]: frac(r["score"]) for r in observations if r["model"] == brief["target"]}
    actual["OS"] = actual.pop("OS_OFF")
    actual.pop("CH_NO")
    assert {k: frac(v) for k, v in outcome["scores"].items()} == actual
    rivals = {r["id"]: r["scores"] for r in brief["rivals"]}
    late = read("data/fable_added_rival.json")
    rivals[late["id"]] = late["scores"]
    original = read("data/fable_original.json")
    predicted = {m: dict(zip(order, values)) for m, values in forecast["candidates"].items()}
    predicted.update(original=original["scores"], leader=rivals["P13"], late=late["scores"])
    for key, val in predicted["asymmetric"].items():
        rule = brief["options"][key]["direction"]
        if rule == "own_step":
            history = [r for r in observations if r["benchmark"] == key
                       and r["model"] in ("Fable 5", "Fable 5.1")]
            scores = {r["model"]: frac(r["score"]) for r in history}
            expected_value = tenth(scores["Fable 5.1"] + F(3, 4)
                                   * (scores["Fable 5.1"] - scores["Fable 5"]))
        else:
            panel = sorted(frac(r["scores"][key]) for r in brief["rivals"])
            assert len(panel) == 13
            expected_value = panel[9 if rule == "high" else 6]
        same(val, expected_value, f"asymmetric/{key}")

    for mask, ids in brief["masks"].items():
        keys = [k for k in ids if k in actual]
        def error(vector, keys=keys):
            return mean(abs(frac(vector[k]) - actual[k]) for k in keys)
        peer_errors = [error(r) for r in rivals.values()]
        assert error(rivals["P13"]) == min(peer_errors)
        for name, vector in predicted.items():
            result = ledger["scores"][name][mask]
            exact = error(vector)
            same(result["mae"], exact, f"{mask}/{name}")
            assert result["included"] == keys
            if "strict_win" in result:
                assert result["strict_win"] == (exact < min(peer_errors))
                assert result["rank_among_rivals"] == 1 + sum(x < exact for x in peer_errors)
        for name, vector in rivals.items():
            same(ledger["full_ranking"][name][mask]["mae"], error(vector), f"{mask}/{name}")

    minimum = []
    for key in brief["masks"]["release_three"]:
        v = [frac(values[key]) for values in original["components"].values()]
        minimum.append(max(F(0), min(v) - actual[key], actual[key] - max(v)))
    same(ledger["old_components_lower_bound"], mean(minimum), "convex-pool lower bound")

    future = read("cases/fable-5-5-2026-11-09/current_forecast.json")
    snapshot = ledger["prospective"]
    assert snapshot["input_sha256"] == future["input_sha256"]
    assert snapshot["cutoff"] == future["cutoff"]
    assert snapshot["weights"] == future["simulation"]["weights"]
    for i, key in enumerate(future["benchmarks"]):
        row = snapshot["benchmarks"][key]
        assert row["baseline"] == future["candidates"]["persistence"][i]
        assert row["central"] == future["central"][i]
        assert row["interval_80"] == future["simulation"]["assumption_based_intervals_80"][key]

    for simulation in [forecast["simulation"], *ledger["sensitivity"].values()]:
        assert sum(simulation["scenario_counts"].values()) == simulation["draws"]
        table = simulation["candidates_by_mask"]
        decision = max(table, key=lambda m: (min(r["win"] for r in table[m].values()),
                        -mean(r["expected_mae"] for r in table[m].values()), m == "central"))
        assert decision == simulation["contest_choice"]
        for masks in table.values():
            for row in masks.values():
                weighted = sum(p * simulation["scenario_counts"][s] / simulation["draws"]
                               for s, p in row["win_by_scenario"].items() if p is not None)
                same(row["win"], frac(weighted), "scenario aggregation")
    if args.pdf:
        verify_pdf(ledger, args.pdf)
    print(f"Verified {cell_count} backtest cells, {len(brief['masks'])} masks, "
          f"{len(predicted)} candidates and {len(rivals)} final rivals.")


if __name__ == "__main__":
    main()
