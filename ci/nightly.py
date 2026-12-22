#!/usr/bin/env python3
"""Report the system's state on main, for nightly.sh. Exits 1 when it is broken.

usage: nightly.py <coverage.json> <insights.json> <unresolved.txt>
"""

import json
import sys


def load(path, default):
    try:
        with open(path) as f:
            return json.load(f)
    except (OSError, ValueError):
        return default


def main():
    coverage_path, insights_path, unresolved_path = sys.argv[1:4]
    services = load(coverage_path, [])
    insights = load(insights_path, []) if insights_path else []
    if isinstance(insights, dict):
        insights = insights.get("insights", [])

    unresolved = sum(s.get("unresolved_total", 0) for s in services)
    breaches = [i for i in insights if i.get("source") == "constraints" and " violated: " in i.get("title", "")]
    unused = [i for i in insights if i.get("source") == "unused-routes"]

    print("## Shopfront on main\n")
    print("| Service | Calls to other services | Resolved | Unresolved |")
    print("|---|---|---|---|")
    for s in services:
        rows = s.get("edge_coverage") or []
        detected = sum(r.get("detected", 0) for r in rows)
        resolved = sum(r.get("resolved", 0) for r in rows)
        print(f"| {s.get('service')} | {detected} | {resolved} | {s.get('unresolved_total', 0)} |")
    print()

    if unresolved:
        print(f"**Broken:** {unresolved} client call(s) reach no route any backend serves.\n")
        print("```")
        with open(unresolved_path) as f:
            print(f.read().rstrip())
        print("```\n")
    if breaches:
        print(f"**Broken:** {len(breaches)} rule(s) from enola-intent.yaml violated.\n")
        for b in breaches:
            where = (b.get("evidence") or [{}])[0]
            print(f"- {b['title']} (`{where.get('file')}:{where.get('line')}`)")
        print()
    for u in unused:
        print(f"For information: {u['title']}.\n")
    if not unresolved and not breaches:
        print("Every client call reaches a route a backend serves, and every rule holds.")
    return 1 if unresolved or breaches else 0


if __name__ == "__main__":
    sys.exit(main())
