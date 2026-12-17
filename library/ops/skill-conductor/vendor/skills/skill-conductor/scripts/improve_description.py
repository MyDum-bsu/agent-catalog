"""Offline error analysis from the description improvement workflow."""


def classify_failures(eval_results: dict) -> tuple[list[dict], list[dict]]:
    """Return missed activations and false activations from recorded results."""
    failed_triggers = [
        r for r in eval_results["results"]
        if r["should_trigger"] and not r["pass"]
    ]
    false_triggers = [
        r for r in eval_results["results"]
        if not r["should_trigger"] and not r["pass"]
    ]
    return failed_triggers, false_triggers
