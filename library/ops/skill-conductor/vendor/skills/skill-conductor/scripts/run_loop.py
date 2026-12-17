"""Offline holdout split from the evaluation loop. No model calls."""

import random


def split_eval_set(eval_set: list[dict], holdout: float, seed: int = 42) -> tuple[list[dict], list[dict]]:
    """Split eval set into train and test sets, stratified by should_trigger."""
    if not 0 < holdout < 1:
        raise ValueError("Expected a holdout fraction between zero and one")
    if any(type(e["should_trigger"]) is not bool for e in eval_set):
        raise ValueError("Expected boolean labels")
    rng = random.Random(seed)

    # Separate by should_trigger
    trigger = [e for e in eval_set if e["should_trigger"]]
    no_trigger = [e for e in eval_set if not e["should_trigger"]]

    if min(len(trigger), len(no_trigger)) < 2:
        raise ValueError("Both splits require positive and negative cases")

    # Shuffle each group
    rng.shuffle(trigger)
    rng.shuffle(no_trigger)

    # Calculate split points
    n_trigger_test = max(1, int(len(trigger) * holdout))
    n_no_trigger_test = max(1, int(len(no_trigger) * holdout))

    # Split
    test_set = trigger[:n_trigger_test] + no_trigger[:n_no_trigger_test]
    train_set = trigger[n_trigger_test:] + no_trigger[n_no_trigger_test:]

    return train_set, test_set
