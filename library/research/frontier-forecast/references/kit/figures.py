"""Render the paper's vector figures from ledger.json."""
from pathlib import Path

import matplotlib

matplotlib.use("Agg")

import matplotlib.pyplot as plt
import numpy as np
from matplotlib.colors import TwoSlopeNorm

from forecast import read

ROOT = Path(__file__).resolve().parent
OUTPUT = ROOT / "figures"
SHORT = {"TB4": "TB4", "FR": "FC", "CU": "CB", "AU": "AB", "HLE": "HLE",
         "SC": "TBS", "OS": "OSW", "CH": "CHT"}
PROSPECTIVE_LABELS = {
    "FR2": "FrontierCode 2.0 (xhigh)", "FSWE": "FrontierSWE v2",
    "AU_Z": "AutomationBench (Max)", "SC": "Terminal-Bench-Science",
    "OS_OFF": "OSWorld 2.1 (offline partial)", "HLE": "HLE (with tools)",
    "CH_NO": "Chartography (no tools)", "WANDR": "WANDR (relaxed)",
}
BLUE, RED, GREEN, GREY = "#2166ac", "#b2182b", "#4d9221", "#626262"

plt.rcParams.update({
    "font.family": "serif",
    "font.serif": ["STIXGeneral"],
    "font.size": 9,
    "axes.labelsize": 9,
    "axes.titlesize": 9,
    "xtick.labelsize": 8,
    "ytick.labelsize": 8,
    "legend.fontsize": 8,
    "axes.linewidth": 0.65,
    "axes.spines.top": False,
    "axes.spines.right": False,
    "grid.linewidth": 0.45,
    "grid.alpha": 0.35,
    "pdf.fonttype": 42,
    "savefig.bbox": "tight",
    "savefig.pad_inches": 0.04,
})


def save(fig, name):
    fig.savefig(OUTPUT / f"{name}.pdf", metadata={"CreationDate": None, "ModDate": None})
    plt.close(fig)


def historical(ledger):
    folds = ledger["backtest"]["folds"]
    keys = [key for key in SHORT if any(key in fold["results"] for fold in folds)]
    delta = np.full((len(folds), len(keys)), np.nan)
    for i, fold in enumerate(folds):
        for j, key in enumerate(keys):
            if key in fold["results"]:
                row = fold["results"][key]
                delta[i, j] = abs(row["persistence"] - row["actual"]) - abs(row["trend"] - row["actual"])
    limit = np.nanmax(np.abs(delta))
    cmap = matplotlib.colormaps["RdBu"].copy()
    cmap.set_bad("#f0f0f0")
    fig, ax = plt.subplots(figsize=(6.35, 2.35), layout="constrained")
    plot = ax.imshow(delta, cmap=cmap, norm=TwoSlopeNorm(0, -limit, limit), aspect="auto")
    ax.set_xticks(range(len(keys)), [SHORT[k] for k in keys])
    ax.set_yticks(range(len(folds)), [fold["target"] for fold in folds])
    ax.set_xticks(np.arange(-0.5, len(keys)), minor=True)
    ax.set_yticks(np.arange(-0.5, len(folds)), minor=True)
    ax.grid(which="minor", color="white", linewidth=1)
    ax.tick_params(which="both", length=0, pad=5)
    ax.spines[["bottom", "left"]].set_visible(False)
    for i, j in np.argwhere(np.isfinite(delta)):
        value = delta[i, j]
        ax.text(j, i, f"{value:+.1f}" if abs(value) > 0.05 else "0.0",
                ha="center", va="center", color="white" if abs(value) > limit * 0.64 else "black")
    fig.colorbar(plot, ax=ax, shrink=0.9, pad=0.02, label="Reduction in absolute error (pp)")
    save(fig, "backtest")


def replay(ledger):
    fig, (left, right) = plt.subplots(1, 2, figsize=(6.5, 2.65),
                                      gridspec_kw={"width_ratios": [1, 1.55]}, layout="constrained")
    lineage = ("Fable 5", "Fable 5.1", "Fable 5.2")
    for key, color, marker, label in [("TB4", BLUE, "s", "Terminal-Bench 4.0"),
                                      ("SC", RED, "o", "Terminal-Bench-Science")]:
        values = {}
        for row in ledger["observations"]:
            if row["model"] in lineage and row["benchmark"] == key:
                values[row["model"]] = row["score"]
        scores = [values[model] for model in lineage]
        left.plot([0, 1], scores[:2], color=color, marker=marker, ms=4.5, lw=1.1, label=label)
        left.plot([1, 2], scores[1:], color=color, lw=1, ls="--")
        left.scatter(2, scores[-1], color=color, marker=marker, s=22, facecolors="white", zorder=3)
    left.set_xticks([0, 1, 2], ["Fable 5", "5.1", "5.2"])
    left.set_ylabel("Published score (%)")
    left.set_title("(a) Fable release history", loc="left")
    left.grid(axis="y")
    left.legend(loc="lower right", frameon=False)

    errors = {method: ledger["scores"][method]["system_card_seven_with_proxy"]["signed_errors"]
              for method in ("original", "central", "asymmetric")}
    keys = list(errors["original"])
    y = np.arange(len(keys))
    for (method, color, marker, label), offset in zip(
        [("original", GREY, "x", "October entry"), ("central", BLUE, "s", "Central"),
         ("asymmetric", GREEN, "o", "Asymmetric")], (-0.22, 0, 0.22), strict=True
    ):
        right.scatter([errors[method][key] for key in keys], y + offset, color=color,
                      marker=marker, s=23, linewidth=1, label=label, zorder=3)
    right.set_yticks(y, [SHORT[k] for k in keys])
    right.invert_yaxis()
    right.axvline(0, color="#333333", lw=0.75)
    right.set_xlabel("Forecast minus published score (pp)")
    right.set_title("(b) Fable 5.2 forecast errors", loc="left")
    right.grid(axis="x")
    right.legend(loc="upper center", bbox_to_anchor=(0.5, -0.20), ncol=3, frameon=False)
    save(fig, "replay")


def prospective(ledger):
    rows = ledger["prospective"]["benchmarks"]
    keys = list(rows)
    y = np.arange(len(keys))
    fig, ax = plt.subplots(figsize=(6.45, 2.8), layout="constrained")
    lower, upper = zip(*(r["interval_80"] for r in rows.values()))
    ax.hlines(y, lower, upper, color=BLUE, linewidth=1.1, label="80% model interval")
    ax.scatter([r["central"] for r in rows.values()], y, color=BLUE, s=28, zorder=3,
               label="Fable 5.5 forecast")
    ax.scatter([r["baseline"] for r in rows.values()], y, facecolors="white", edgecolors=GREY,
               marker="s", s=25, linewidth=1, zorder=4, label="Fable 5.2 published")
    ax.set_yticks(y, [PROSPECTIVE_LABELS[k] for k in keys])
    ax.invert_yaxis()
    ax.set_xlabel("Benchmark score (%)")
    ax.set_xlim(40, 100)
    ax.grid(axis="x")
    ax.legend(loc="lower center", bbox_to_anchor=(0.5, 1.01), ncol=3, frameon=False)
    save(fig, "prospective")


def main():
    OUTPUT.mkdir(exist_ok=True)
    ledger = read(ROOT / "ledger.json")
    historical(ledger)
    replay(ledger)
    prospective(ledger)


if __name__ == "__main__":
    main()
