"""Verify offline callers use the native algorithms without altering map geometry."""
import json
import math
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT=Path(__file__).resolve().parents[1]
class NativeGenerationTests(unittest.TestCase):
 def test_offline_maps(self):
  cases=[("generate_interchange_map.py","internal/testdata/legacy_maps/Map2/road.json"),
         ("generate_radial_grid_map.py","internal/testdata/legacy_maps/Map1/road.json"),
         ("generate_map3.py","example/Map3/road.json")]
  for script,fixture in cases:
   with self.subTest(script=script),tempfile.TemporaryDirectory(prefix="traffic-map-check-") as output:
    env=dict(os.environ,TRAFFIC_GENERATED_OUTPUT=output)
    subprocess.run([sys.executable,str(ROOT/"scripts"/script)],cwd=ROOT,env=env,check=True,capture_output=True)
    actual=json.loads((Path(output)/"road.json").read_text())
    expected=json.loads((ROOT/fixture).read_text(encoding="utf-8-sig"))
    nodes={n["id"]:n for n in expected["intersections"]};ways={w["id"]:w for w in expected["ways"]}
    self.assertEqual(len(nodes),len(actual["intersections"]));self.assertEqual(len(ways),len(actual["ways"]))
    self.assertEqual(actual["interchanges"],expected["interchanges"])
    for n in actual["intersections"]:
     old=nodes[n["id"]]
     self.assertLess(math.dist(tuple(n["position"].values()),tuple(old["position"].values())),1e-4)
     self.assertEqual(n.get("elevation",0),old.get("elevation",0))
     connections=lambda item:{(c["from_way_id"],c["to_way_id"]):c["lane_connections"] for c in item.get("traffic_control",{}).get("connections",[])}
     self.assertEqual(connections(n),connections(old),n["id"])
    for w in actual["ways"]:
     old=ways[w["id"]]
     for key in ("from","to","lanes","lane_width","role","structure"):
      self.assertEqual(w.get(key),old.get(key),(w["id"],key))
     self.assertAlmostEqual(w["speed_limit"],old["speed_limit"],places=6)
     self.assertEqual(len(w.get("points",[])),len(old.get("points",[])))
     for a,b in zip(w.get("points",[]),old.get("points",[])):
      self.assertLess(math.hypot(a["x"]-b["x"],a["y"]-b["y"]),1e-4)
    if script=="generate_interchange_map.py":
     subprocess.run([sys.executable,str(ROOT/"scripts/test_interchange_geometry.py")],cwd=ROOT,
                    env=dict(env,TRAFFIC_MAP2_ROAD=str(Path(output)/"road.json")),check=True,capture_output=True)
if __name__=="__main__":unittest.main()
