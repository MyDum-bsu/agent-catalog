"""Score recorded trigger outcomes without starting a provider or editing a client."""


def summarize(skill_name: str, description: str, eval_set: list[dict],
              query_triggers: dict[str, list[bool]], trigger_threshold: float = 0.5) -> dict:
    """Require observations for every unique query before scoring."""
    query_items = {item["query"]: item for item in eval_set}
    if not eval_set or len(query_items) != len(eval_set) or query_items.keys() != query_triggers.keys():
        raise ValueError("Expected one set of observations per query")
    if isinstance(trigger_threshold, bool) or not 0 < trigger_threshold <= 1:
        raise ValueError("Invalid threshold")
    if any(type(item["should_trigger"]) is not bool for item in eval_set):
        raise ValueError("Expected boolean labels")
    results = []
    for query, triggers in query_triggers.items():
        if not isinstance(triggers, list) or not triggers or any(type(t) is not bool for t in triggers):
            raise ValueError("Expected nonempty lists of boolean observations")
        item = query_items[query]
        trigger_rate = sum(triggers) / len(triggers)
        should_trigger = item["should_trigger"]
        if should_trigger:
            did_pass = trigger_rate >= trigger_threshold
        else:
            did_pass = trigger_rate < trigger_threshold
        results.append({
            "query": query,
            "should_trigger": should_trigger,
            "trigger_rate": trigger_rate,
            "triggers": sum(triggers),
            "runs": len(triggers),
            "pass": did_pass,
        })

    passed = sum(1 for r in results if r["pass"])
    total = len(results)

    return {
        "skill_name": skill_name,
        "description": description,
        "results": results,
        "summary": {
            "total": total,
            "passed": passed,
            "failed": total - passed,
        },
    }
