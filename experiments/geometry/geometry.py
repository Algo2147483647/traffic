"""Runnable alternatives. The host validates every output before commit."""
import json, sys
r = json.load(sys.stdin)
p, cap = r["payload"], r["capability"]
result = {k: r[k] for k in ("contract_version", "algorithm", "algorithm_version", "capability", "stamp", "request", "input_tick")}
# Mirror the complete road geometry about the vertical city centre.
axis = p["settings"]["bounds"]["min_x"] + p["settings"]["bounds"]["max_x"]
for node in p["intersections"].values(): node["position"]["x"] = axis - node["position"]["x"]
for way in p["ways"]:
    for curve in way["reference_line"]:
        for control in curve["controls"]:
            control["x"] = axis - control["x"]
        for key in ("bank_start", "bank_end"):
            if key in curve:
                curve[key] = -curve[key]
    for section in way.get("cross_sections", []):
        if "offset" in section:
            section["offset"] = -section["offset"]
for interchange in p.get("interchanges", {}).values(): interchange["center"]["x"] = axis - interchange["center"]["x"]
out = p
result["payload"] = out
print(json.dumps(result))
