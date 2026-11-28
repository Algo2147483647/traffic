"""Runnable alternatives. The host validates every output before commit."""
import json, sys
r = json.load(sys.stdin)
p, cap = r["payload"], r["capability"]
result = {k: r[k] for k in ("contract_version", "algorithm", "algorithm_version", "capability", "stamp", "request", "input_tick")}
# Select a different native phase-generation tolerance, then recompute plans.
for node in p["intersections"].values():
    control = node.get("traffic_control", {})
    phases = control.get("phases", [])
    if phases: phases.reverse()
    control["offset_seconds"] = control.get("offset_seconds", 0) + 5
out = p
result["payload"] = out
print(json.dumps(result))
