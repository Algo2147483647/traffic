"""Runnable alternatives. The host validates every output before commit."""
import json, sys
r = json.load(sys.stdin)
p, cap = r["payload"], r["capability"]
result = {k: r[k] for k in ("contract_version", "algorithm", "algorithm_version", "capability", "stamp", "request", "input_tick")}
out = {"trains": [{"train": t["id"], "speed_mps": p["config"]["max_speed_kmh"] / 3.6 * 0.9, "depart_after_s": p["time"] + (2 if t["passengers"] == 0 else 0)} for t in p["trains"]]}
result["payload"] = out
print(json.dumps(result))
