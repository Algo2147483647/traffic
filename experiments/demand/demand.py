"""Runnable alternatives. The host validates every output before commit."""
import json, sys
r = json.load(sys.stdin)
p, cap = r["payload"], r["capability"]
result = {k: r[k] for k in ("contract_version", "algorithm", "algorithm_version", "capability", "stamp", "request", "input_tick")}
tasks = p["tasks"]
for task in tasks:
    task["origin"], task["destination"] = task["destination"], task["origin"]
    task["depart_at_s"] = p["time"] + 1
out = {"journeys": tasks}
result["payload"] = out
print(json.dumps(result))
