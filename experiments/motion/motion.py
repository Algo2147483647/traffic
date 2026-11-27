"""Runnable alternatives. The host validates every output before commit."""
import json, sys
r = json.load(sys.stdin)
p, cap = r["payload"], r["capability"]
result = {k: r[k] for k in ("contract_version", "algorithm", "algorithm_version", "capability", "stamp", "request", "input_tick")}
tasks = p["tasks"]
factor = max(0.1, min(1, r.get("parameters", {}).get("speed_factor", 0.9)))
for task in tasks:
    task["speed_mps"] *= factor
    task["merge_priority"] = 0.1 if task["entity"] % 2 == 0 else 0
out = {"motions": tasks}
result["payload"] = out
print(json.dumps(result))
