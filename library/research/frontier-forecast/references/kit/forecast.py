"""Dated benchmark forecasts and contest scoring. Python 3.11+, standard library."""
from __future__ import annotations

import argparse
import hashlib
import json
import math
import random
from collections import defaultdict
from datetime import date, timedelta
from decimal import Decimal
from itertools import pairwise
from pathlib import Path
from statistics import mean, median

METHODS = ("persistence", "trend", "central", "asymmetric")
DEFAULT_WEIGHTS = {"central": 0.5, "trend": 0.25, "asymmetric": 0.25}


class InputError(ValueError):
    """The available evidence cannot support the requested calculation."""


class NoEvidence(InputError):
    """No eligible numeric anchor exists for a particular benchmark."""


def read(path):
    return json.loads(Path(path).read_text(encoding="utf-8"))


def encode(value):
    return json.dumps(value, ensure_ascii=False, indent=2, allow_nan=False) + "\n"


def write(path, value):
    Path(path).write_text(encode(value), encoding="utf-8")


def day(value):
    parsed = date.fromisoformat(value)
    if parsed.isoformat() != value:
        raise InputError(f"expected YYYY-MM-DD, got {value!r}")
    return parsed


def number(value, label, lower=0, upper=100):
    if type(value) not in (int, float) or not lower <= value <= upper:
        raise InputError(f"{label}: expected number in [{lower}, {upper}]")
    return value


def text_field(value, label):
    if not isinstance(value, str) or not value.strip():
        raise InputError(f"{label}: expected nonempty text")


def unique_ids(ids, label):
    if not isinstance(ids, list) or not ids or len(set(ids)) != len(ids):
        raise InputError(f"{label}: expected a nonempty list of distinct IDs")


def validate(archive):
    sources, models, benchmarks = (archive[k] for k in ("sources", "models", "benchmarks"))
    for key, source in sources.items():
        day(source["published"])
        for field in ("title", "url"):
            text_field(source[field], f"{key}.{field}")
    for key, model in models.items():
        day(model["released"])
        text_field(model["family"], f"{key}.family")
    for key, spec in benchmarks.items():
        for field in ("label", "setting", "group"):
            text_field(spec[field], f"{key}.{field}")
    seen = set()
    for row in archive["observations"]:
        model, benchmark, source = (row[k] for k in ("model", "benchmark", "source"))
        if model not in models or benchmark not in benchmarks or source not in sources:
            raise InputError(f"unknown model, benchmark or source: {row}")
        available = sources[source]["published"]
        if available < models[model]["released"]:
            raise InputError(f"measurement dated before model release: {row}")
        key = (model, benchmark, available)
        if key in seen:
            raise InputError(f"duplicate observation on one date: {key}")
        seen.add(key)
        number(row["score"], f"{model}/{benchmark}")
        text_field(row["location"], f"{key}.location")


def latest_rows(archive, benchmark, target, cutoff):
    sources, models = archive["sources"], archive["models"]
    rows = sorted(archive["observations"], key=lambda r: sources[r["source"]]["published"])
    eligible = {}
    for row in rows:
        name = row["model"]
        if (row["benchmark"] == benchmark and name != target
                and sources[row["source"]]["published"] <= cutoff
                and models[name]["released"] <= cutoff):
            eligible[name] = row
    return sorted(eligible.values(), key=lambda r: (models[r["model"]]["released"], r["model"]))


def clip(value):
    return min(100, max(0, value))


def quantile(sorted_values, q):
    position = q * (len(sorted_values) - 1)
    index = math.floor(position)
    fraction = position - index
    if fraction == 0:
        return sorted_values[index]
    return sorted_values[index] * (1 - fraction) + sorted_values[index + 1] * fraction


def components(rows, models, family, crowd, prior, direction):
    by_family = defaultdict(list)
    for row in rows:
        by_family[models[row["model"]]["family"]].append(row["score"])
    own = by_family.get(family, [])
    crowd_center = median(crowd) if crowd else None
    if own:
        baseline, anchor = own[-1], "family"
    elif prior is not None:
        baseline, anchor = prior, "explicit_prior"
    elif crowd:
        baseline, anchor = crowd_center, "crowd"
    elif by_family:
        baseline, anchor = median([series[-1] for series in by_family.values()]), "peer_median"
    else:
        raise NoEvidence("no dated observation, crowd entry or explicit prior")

    deltas = {
        name: [b - a for a, b in pairwise(series)]
        for name, series in by_family.items()
    }
    own_steps = deltas.get(family, [])
    peers = [median(steps) for name, steps in deltas.items() if name != family and steps]
    peer_delta = median(peers) if peers else 0
    # Two virtual peer steps shrink noisy within-family gains. Cold starts use their anchor.
    shift = ((len(own_steps) * (median(own_steps) if own_steps else 0) + 2 * peer_delta)
             / (len(own_steps) + 2)) if own else 0
    trend = clip(baseline + shift)
    central = trend if crowd_center is None else (trend + crowd_center) / 2
    if direction == "own_step" and own_steps:
        asymmetric = clip(baseline + 0.75 * own_steps[-1])
    elif direction in ("low", "high") and crowd:
        asymmetric = quantile(sorted(crowd), 0.25 if direction == "low" else 0.75)
    elif direction == "median" and crowd:
        asymmetric = crowd_center
    else:
        asymmetric = central
    return {
        "persistence": baseline, "trend": trend, "central": central,
        "asymmetric": asymmetric, "crowd": crowd_center,
        "anchor": anchor, "own_steps": own_steps, "peer_delta": peer_delta, "rows": rows,
    }


def resolve_inputs(archive, brief):
    target, family, cutoff = (brief[k] for k in ("target", "family", "cutoff"))
    day(cutoff)
    text_field(target, "target")
    text_field(family, "family")
    target_model = archive["models"].get(target)
    if target_model and (target_model["family"] != family or target_model["released"] <= cutoff):
        raise InputError("known target requires the registered family and a pre-release cutoff")
    order = brief["benchmarks"]
    unique_ids(order, "benchmarks")
    if not set(order) <= archive["benchmarks"].keys():
        raise InputError("brief references an unknown benchmark ID")
    sources = archive["sources"]
    rivals = {}
    for row in brief.get("rivals", []):
        name = row["id"]
        text_field(name, "rival id")
        if name in rivals or set(row["scores"]) != set(order):
            raise InputError(f"{name}: duplicate or incomplete rival")
        text_field(row["location"], f"{name}.location")
        if row["source"] not in sources or sources[row["source"]]["published"] > cutoff:
            raise InputError(f"{name}: source unavailable at cutoff")
        rivals[name] = [number(row["scores"][k], f"{name}/{k}") for k in order]
    peers = brief.get("peer_families")
    if peers is not None:
        if not isinstance(peers, list) or len(peers) != len(set(peers)):
            raise InputError("peer_families: expected a list of distinct family names")
        known_families = {m["family"] for m in archive["models"].values()}
        if not set(peers) <= known_families:
            raise InputError("peer_families references an unknown family")
    configs = brief.get("options", {})
    if not configs.keys() <= set(order):
        raise InputError("options reference an out-of-scope benchmark")
    parts = {}
    for index, key in enumerate(order):
        config = configs.get(key, {})
        if set(config) - {"direction", "sigma", "prior"}:
            raise InputError(f"{key}: unknown option")
        direction = config.get("direction", "neutral")
        if direction not in ("neutral", "own_step", "high", "low", "median"):
            raise InputError(f"{key}: invalid scenario direction")
        prior = config.get("prior")
        if prior is not None:
            number(prior["score"], f"{key}.prior")
            text_field(prior["location"], f"{key}.prior.location")
            if prior["source"] not in sources or sources[prior["source"]]["published"] > cutoff:
                raise InputError(f"{key}: prior source unavailable at cutoff")
        rows = latest_rows(archive, key, target, cutoff)
        if peers is not None:
            rows = [r for r in rows if archive["models"][r["model"]]["family"] in [family, *peers]]
        try:
            parts[key] = components(rows, archive["models"], family,
                                    [v[index] for v in rivals.values()],
                                    prior["score"] if prior else None, direction)
        except NoEvidence as error:
            raise NoEvidence(f"{key}: {error}") from error
        parts[key]["prior"] = prior
        parts[key]["direction"] = direction
    return order, rivals, parts


def masks_for(brief, order):
    masks = brief.get("masks", {"all": order})
    if not masks:
        raise InputError("at least one mask required")
    for name, ids in masks.items():
        unique_ids(ids, name)
        if not set(ids) <= set(order):
            raise InputError(f"{name}: unknown benchmark in mask")
    return {name: [order.index(key) for key in ids] for name, ids in masks.items()}


def abs_sum(vector, outcome, indices):
    return sum(abs(vector[index] - outcome[index]) for index in indices)


def rounded(value):
    # Entry format is one decimal; add a guard for binary representations at a half-tenth.
    return math.floor(value * 10 + 0.5 + 1e-10) / 10


def simulate(archive, brief, order, candidates, rivals, masks):
    weights = brief.get("weights", DEFAULT_WEIGHTS)
    if not weights or not set(weights) <= set(METHODS):
        raise InputError("use scenario weights for persistence, central, trend or asymmetric")
    for key, value in weights.items():
        number(value, f"weight/{key}", 0, 1)
    if not math.isclose(sum(weights.values()), 1, abs_tol=1e-9):
        raise InputError("scenario weights must sum to 1")
    scenarios = [name for name in (*DEFAULT_WEIGHTS, "persistence") if name in weights]
    seed, draws = brief.get("seed", 20261019), brief.get("draws", 5000)
    if type(seed) is not int or type(draws) is not int or not 100 <= draws <= 50000:
        raise InputError("seed must be integer; draws must be integer in [100, 50000]")
    sigmas = [number(brief.get("options", {}).get(k, {}).get("sigma", 5), f"{k}.sigma", 0.1)
              for k in order]
    groups = [archive["benchmarks"][k]["group"] for k in order]
    rng = random.Random(seed)
    intervals = [[] for _ in order]
    counts = defaultdict(int)
    wins = defaultdict(int)
    expected = defaultdict(float)
    for scenario in rng.choices(scenarios, weights=[weights[s] for s in scenarios], k=draws):
        counts[scenario] += 1
        common = rng.gauss(0, 1)
        shared = {group: rng.gauss(0, 1) for group in dict.fromkeys(groups)}
        truth = [
            clip(center + sigma * (0.5 * common + 0.5 * shared[group]
                                   + math.sqrt(0.5) * rng.gauss(0, 1)))
            for center, sigma, group in zip(candidates[scenario], sigmas, groups)
        ]
        for samples, value in zip(intervals, truth):
            samples.append(value)
        for name, indices in masks.items():
            best = min((abs_sum(rival, truth, indices) for rival in rivals.values()), default=math.inf)
            for method, vector in candidates.items():
                error = abs_sum(vector, truth, indices)
                expected[method, name] += error / len(indices) / draws
                if rivals and error < best - 1e-9:
                    wins[method, name, scenario] += 1
    stats = {}
    for method in candidates:
        stats[method] = {}
        for name in masks:
            stats[method][name] = {
                "expected_mae": expected[method, name],
                "win": sum(wins[method, name, s] for s in scenarios) / draws if rivals else None,
                "win_by_scenario": {
                    s: wins[method, name, s] / counts[s] if rivals and counts[s] else None
                    for s in scenarios
                },
            }
    choice = None
    if rivals:
        choice = max(candidates, key=lambda m: (min(v["win"] for v in stats[m].values()),
                     -mean(v["expected_mae"] for v in stats[m].values()), m == "central"))
    return {
        "assumption_based_intervals_80": {
            k: [rounded(quantile(sorted(values), q)) for q in (0.1, 0.9)]
            for k, values in zip(order, intervals)
        },
        "seed": seed, "draws": draws, "scenario_counts": dict(counts),
        "weights": weights, "sigmas": dict(zip(order, sigmas)),
        "candidates_by_mask": stats, "contest_choice": choice,
    }


def predict(archive, brief):
    validate(archive)
    order, rivals, parts = resolve_inputs(archive, brief)
    masks = masks_for(brief, order)
    methods = METHODS + ("crowd",) if rivals else METHODS
    candidates = {m: [rounded(parts[k][m]) for k in order] for m in methods}
    settings = {key: archive["benchmarks"][key] for key in order}
    used_models = {row["model"] for part in parts.values() for row in part["rows"]}
    source_ids = {row["source"] for part in parts.values() for row in part["rows"]}
    source_ids.update(part["prior"]["source"] for part in parts.values() if part["prior"])
    source_ids.update(row["source"] for row in brief.get("rivals", []))
    sources = {key: archive["sources"][key] for key in sorted(source_ids)}
    model_index = {key: archive["models"][key] for key in sorted(used_models)}
    frozen = [brief, settings, parts, sources, model_index]
    digest = hashlib.sha256(json.dumps(frozen, sort_keys=True).encode()).hexdigest()
    return {
        "method_version": "1.0", "target": brief["target"], "cutoff": brief["cutoff"],
        "input_sha256": digest,
        "benchmarks": order, "settings": settings, "models": model_index,
        "masks": {key: [order[i] for i in ids] for key, ids in masks.items()},
        "central": candidates["central"], "candidates": candidates, "evidence": parts,
        "rivals": brief.get("rivals", []), "sources": sources,
        "simulation": simulate(archive, brief, order, candidates, rivals, masks),
    }


def score(vector, outcomes, masks):
    unknown = outcomes.keys() - vector.keys()
    if unknown:
        raise InputError(f"outcomes for unknown benchmark IDs: {sorted(unknown)}")
    for key, value in outcomes.items():
        number(value, f"{key}.actual")
    results = {}
    for name, keys in masks.items():
        ids = [k for k in keys if k in outcomes]
        errors = {k: Decimal(str(vector[k])) - Decimal(str(outcomes[k])) for k in ids}
        results[name] = {
            "n": len(ids), "included": ids, "missing": [k for k in keys if k not in outcomes],
            "mae": float(mean(map(abs, errors.values()))) if errors else None,
            "signed_errors": {k: float(error) for k, error in errors.items()},
        }
    return results


def evaluate(report, actual):
    if report["target"] != actual["target"]:
        raise InputError("outcome model differs from the saved forecast target")
    scores, provenance = actual["scores"], actual["provenance"]
    if set(scores) != set(provenance):
        raise InputError("each actual score needs a source and location")
    for key, source in provenance.items():
        for field in ("url", "location"):
            text_field(source[field], f"{key}.{field}")
        if day(source["published"]) <= day(report["cutoff"]):
            raise InputError(f"{key}: actual is not dated after the forecast")
    masks = report["masks"]
    by_candidate = {m: score(dict(zip(report["benchmarks"], v)), scores, masks)
                    for m, v in report["candidates"].items()}
    by_rival = {r["id"]: score(r["scores"], scores, masks) for r in report["rivals"]}
    closing_dates = [day(p["published"]) for p in provenance.values()]
    if "submission_deadline" in actual:
        closing_dates.append(day(actual["submission_deadline"]))
    for rival in actual.get("additional_rivals", []):
        name, source = rival["id"], rival["provenance"]
        text_field(name, "additional rival ID")
        for field in ("url", "location"):
            text_field(source[field], f"{name}.{field}")
        published = day(source["published"])
        if (not closing_dates or published <= day(report["cutoff"])
                or published >= min(closing_dates)):
            raise InputError(f"{name}: cannot verify a submission after cutoff and before scoring")
        if name in by_rival or set(rival["scores"]) != set(report["benchmarks"]):
            raise InputError(f"{name}: duplicate or incomplete additional rival")
        for key, value in rival["scores"].items():
            number(value, f"{name}/{key}")
        by_rival[name] = score(rival["scores"], scores, masks)
    for result in by_candidate.values():
        for mask, row in result.items():
            errors = [r[mask]["mae"] for r in by_rival.values() if r[mask]["mae"] is not None]
            row["rank_among_rivals"] = (1 + sum(e < row["mae"] for e in errors)
                                         if errors else None)
            row["strict_win"] = (row["mae"] < min(errors) if errors else None)
    return {
        "target": actual["target"], "input_sha256": report["input_sha256"],
        "by_candidate": by_candidate, "by_rival": by_rival, "actual": actual,
    }


def backtest(archive, targets):
    validate(archive)
    releases = archive["models"]
    folds = []
    unique_ids(targets, "backtest targets")
    for target in targets:
        meta = releases[target]
        released = meta["released"]
        cutoff = (day(released) - timedelta(days=1)).isoformat()
        results, missing = {}, []
        for row in archive["observations"]:
            if row["model"] != target or archive["sources"][row["source"]]["published"] != released:
                continue
            key = row["benchmark"]
            hist = latest_rows(archive, key, target, cutoff)
            try:
                result = components(hist, releases, meta["family"], [], None, "neutral")
            except NoEvidence:
                missing.append(key)
                continue
            results[key] = {
                "actual": row["score"], "source": row["source"], "anchor": result["anchor"],
                "persistence": rounded(result["persistence"]), "trend": rounded(result["trend"]),
                "history": hist,
            }
        folds.append({"target": target, "cutoff": cutoff, "results": results, "unscored": missing})
    for fold in folds:
        rows = list(fold["results"].values())
        fold["mae"] = {m: mean(abs(x[m] - x["actual"]) for x in rows) if rows else None
                       for m in ("persistence", "trend")}
    scored = [f for f in folds if f["results"]]
    return {
        "folds": folds, "n_releases": len(scored), "n_cells": sum(len(f["results"]) for f in scored),
        "release_macro_mae": {m: mean(f["mae"][m] for f in scored) if scored else None
                              for m in ("persistence", "trend")},
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_subparsers(dest="command", required=True)
    for command, inputs in {
        "predict": ("archive", "brief"),
        "backtest": ("archive", "targets"),
        "score": ("forecast", "outcomes"),
    }.items():
        mode = modes.add_parser(command)
        for argument in inputs:
            mode.add_argument(argument)
        mode.add_argument("-o", "--output", required=True)
    args = parser.parse_args()
    try:
        if args.command == "predict":
            result = predict(read(args.archive), read(args.brief))
        elif args.command == "backtest":
            result = backtest(read(args.archive), read(args.targets))
        else:
            result = evaluate(read(args.forecast), read(args.outcomes))
        write(args.output, result)
    except (ValueError, KeyError, TypeError, OSError) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
