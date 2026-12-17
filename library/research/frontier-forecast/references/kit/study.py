"""Recreate the Fable case, historical backtest, and paper's numeric ledger."""
from copy import deepcopy
from decimal import ROUND_HALF_UP, Decimal
from pathlib import Path
from statistics import mean

from forecast import backtest, evaluate, predict, read, write

ROOT = Path(__file__).resolve().parent
DATA = ROOT / "data"
MASKS = (
    "release_three", "release_plus_offline_proxy", "system_card_six", "system_card_seven_with_proxy"
)
METHODS = ("persistence", "trend", "central", "asymmetric", "crowd", "original", "leader", "late")
METHOD_LABELS = (
    "Persistence", "Trend", "Central", "Asymmetric", "Crowd median",
    "October entry", "Leading entry", "Late entry",
)


def replay_actual(archive, brief):
    rows = {r["benchmark"]: r for r in archive["observations"] if r["model"] == brief["target"]}
    mapping = read(DATA / "fable_masks_actual.json")
    aliases = mapping["aliases"]
    matched = {k: rows[aliases.get(k, k)] for k in brief["benchmarks"] if aliases.get(k, k) in rows}
    extra = read(DATA / "fable_added_rival.json")
    return {
        "target": brief["target"], "scores": {k: r["score"] for k, r in matched.items()},
        "provenance": {k: {**archive["sources"][r["source"]], "location": r["location"]}
                       for k, r in matched.items()},
        "additional_rivals": [{k: extra[k] for k in ("id", "scores")} | {"provenance": {
            **archive["sources"][extra["source"]], "location": extra["location"],
        }}],
        "replay_only_aliases": aliases, "replay_note": mapping["note"],
    }


def build():
    archive, brief = read(DATA / "archive.json"), read(DATA / "fable_replay.json")
    original = read(DATA / "fable_original.json")
    historical = backtest(archive, read(DATA / "backtest_targets.json"))
    forecast = predict(archive, brief)
    outcome = replay_actual(archive, brief)
    scoring_input = deepcopy(forecast)
    scoring_input["candidates"]["original"] = [original["scores"][k] for k in brief["benchmarks"]]
    scored = evaluate(scoring_input, outcome)
    ranking = scored["by_candidate"] | {
        "leader": scored["by_rival"]["P13"], "late": scored["by_rival"]["P15"]
    }
    sensitivity = {}
    for sigma in (2.5, 5, 10):
        config = deepcopy(brief)
        for key in config["benchmarks"]:
            config["options"][key]["sigma"] = sigma
        sensitivity[str(sigma)] = predict(archive, config)["simulation"]
    subset = [f for f in historical["folds"] if f["target"] not in ("Opus 5", "Opus 5.5")]
    macro_subset = {m: mean(f["mae"][m] for f in subset) for m in ("persistence", "trend")}
    lower = {}
    for key in brief["masks"]["release_three"]:
        values = [v[key] for v in original["components"].values()]
        actual = outcome["scores"][key]
        lower[key] = max(0, min(values) - actual, actual - max(values))
    case = ROOT / "cases/fable-5-5-2026-11-09/current_forecast.json"
    application = read(case)
    intervals = application["simulation"]["assumption_based_intervals_80"]
    prospective = {
        "cutoff": application["cutoff"], "input_sha256": application["input_sha256"],
        "weights": application["simulation"]["weights"],
        "benchmarks": {
            key: {"baseline": baseline, "central": central, "interval_80": intervals[key]}
            for key, baseline, central in zip(application["benchmarks"],
                                               application["candidates"]["persistence"],
                                               application["central"])
        },
    }
    return {
        "prospective": prospective,
        "backtest": historical, "macro_without_opus_5_and_55": macro_subset,
        "forecast": forecast, "outcome": outcome, "scores": ranking,
        "full_ranking": scored["by_rival"], "sensitivity": sensitivity,
        "old_components_lower_bound": mean(lower.values()), "old_components": original["components"],
        "sources": archive["sources"], "observations": archive["observations"],
    }


def display(value, digits):
    return str(Decimal(str(value)).quantize(Decimal(1).scaleb(-digits),
                                            rounding=ROUND_HALF_UP))


def typeset(ledger):
    values = []
    definitions = []
    tables = []

    def record(id, value, source, digits=2, unit="pp"):
        rendered = display(value, digits)
        values.append({"id": id, "value": float(rendered), "source": source,
                       "unit": unit, "digits": digits, "rendered": rendered})
        return rendered

    def macro(name, value, source, digits=2, unit="pp"):
        definitions.append("\\newcommand{\\" + name + "}{"
                           + record(name, value, source, digits, unit) + "}")

    b = ledger["backtest"]
    macro("FoldCount", b["n_releases"], "backtest.n_releases", 0, "releases")
    macro("CellCount", b["n_cells"], "backtest.n_cells", 0, "cells")
    macro("MissingCount", sum(len(f["unscored"]) for f in b["folds"]),
          "backtest.folds.unscored", 0, "cells")
    macro("PersistenceMacro", b["release_macro_mae"]["persistence"], "backtest.release_macro_mae")
    macro("TrendMacro", b["release_macro_mae"]["trend"], "backtest.release_macro_mae")
    macro("SubsetPersistence", ledger["macro_without_opus_5_and_55"]["persistence"],
          "macro_without_opus_5_and_55")
    macro("SubsetTrend", ledger["macro_without_opus_5_and_55"]["trend"], "macro_without_opus_5_and_55")
    macro("BoundOld", ledger["old_components_lower_bound"], "old_components_lower_bound")
    macro("RepeatDraws", ledger["forecast"]["simulation"]["draws"], "forecast.simulation.draws", 0, "draws")
    macro("ReplayOld", ledger["scores"]["original"][MASKS[-1]]["mae"], "scores.original")
    macro("ReplayCentral", ledger["scores"]["central"][MASKS[-1]]["mae"], "scores.central")
    macro("ReplayAsym", ledger["scores"]["asymmetric"][MASKS[-1]]["mae"], "scores.asymmetric")
    macro("ReplayLeader", ledger["scores"]["leader"][MASKS[-1]]["mae"], "scores.leader")
    macro("BacktestFablePersist", next(f for f in b["folds"] if f["target"] == "Fable 5.1")["mae"]["persistence"],
          "backtest.folds.Fable 5.1")
    macro("BacktestFableTrend", next(f for f in b["folds"] if f["target"] == "Fable 5.1")["mae"]["trend"],
          "backtest.folds.Fable 5.1")

    weights = ledger["prospective"]["weights"]
    for name, key in (("FutureTrendWeight", "central"), ("FuturePriorWeight", "persistence"),
                      ("FutureStepWeight", "asymmetric")):
        macro(name, weights[key], "prospective.weights", 2, "probability")
    science = ledger["prospective"]["benchmarks"]["SC"]
    macro("SciencePrior", science["baseline"], "prospective.benchmarks.SC", 1, "%")
    macro("ScienceForecast", science["central"], "prospective.benchmarks.SC", 1, "%")
    macro("ScienceLower", science["interval_80"][0], "prospective.benchmarks.SC", 1, "%")
    macro("ScienceUpper", science["interval_80"][1], "prospective.benchmarks.SC", 1, "%")

    def table(name, rows):
        tables.append("\\newcommand{\\" + name + "}{%\n" + "\n".join(rows) + "\n}")

    table("BacktestRows", [
        " & ".join((f["target"], record(f"{f['target']}-n", len(f["results"]),
                                       "backtest.folds.results", 0, "cells"),
                    record(f"{f['target']}-p", f["mae"]["persistence"], "backtest.folds.mae"),
                    record(f"{f['target']}-t", f["mae"]["trend"], "backtest.folds.mae"))) + r" \\"
        for f in b["folds"]
    ])
    table("ReplayRows", [
        " & ".join([label] + [
            record(f"{method}-{key}", ledger["scores"][method][key]["mae"], f"scores.{method}.{key}")
            for key in MASKS]) + r" \\"
        for method, label in zip(METHODS, METHOD_LABELS)
    ])
    table("PointRows", [
        " & ".join([key] + [
            record(f"{method}-{key}-prediction", ledger["forecast"]["candidates"][method][i],
                   f"forecast.candidates.{method}", 1, "%") for method in ("central", "asymmetric")
        ] + [record(f"{key}-actual", ledger["outcome"]["scores"][key], "outcome.scores", 1, "%")
             if key in ledger["outcome"]["scores"] else "---"]) + r" \\"
        for i, key in enumerate(ledger["forecast"]["benchmarks"])
    ])
    label_by_method = dict(zip(METHODS, METHOD_LABELS))
    table("SensitivityRows", [
        " & ".join([record(f"sigma-{key}", float(key), "sensitivity", 1), label_by_method[sim["contest_choice"]]]
                   + [record(f"{key}-{method}-min-win",
                             100 * min(x["win"] for x in sim["candidates_by_mask"][method].values()),
                             f"sensitivity.{key}.{method}", 1, "%")
                      for method in ("central", "asymmetric", "trend")]) + r" \\"
        for key, sim in ledger["sensitivity"].items()
    ])
    text = "\n".join(definitions + tables) + "\n"
    return values, text


def main():
    ledger = build()
    ledger["values"], tex = typeset(ledger)
    ledger["tolerances"] = {item["id"]: item["digits"] for item in ledger["values"]}
    write(ROOT / "ledger.json", ledger)
    (ROOT / "numbers.tex").write_text(tex, encoding="utf-8")
    write(ROOT / "fable_forecast.json", ledger["forecast"])
    write(ROOT / "fable_outcome.json", ledger["outcome"])


if __name__ == "__main__":
    main()
