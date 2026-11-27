"""Runnable alternatives. The host validates every output before commit."""
import json, sys
r = json.load(sys.stdin)
p, cap = r["payload"], r["capability"]
result = {k: r[k] for k in ("contract_version", "algorithm", "algorithm_version", "capability", "stamp", "request", "input_tick")}
stops = p["stops"]
orders = p["orders"]
waiting = [o["pickup"] for o in orders if o["state"] == "Waiting"]
targets = waiting or [s["id"] for s in stops]
out = {"targets": [{"vehicle": v, "stop": targets[i % len(targets)]} for i, v in enumerate(p["vehicles"])]}
result["payload"] = out
print(json.dumps(result))
