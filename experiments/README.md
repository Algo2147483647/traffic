# Business algorithm capabilities

Algorithms are grouped by business, not by language:

- `road/`: ordinary-road native XYZ authoring and migration closure.
- `interchange/`: native Go topology/geometry closure and external executable adapter.
- `routing/`: route-selection Python worker.
- `signals/`: signal decisions and phase-plan Python workers.
- `motion/`: vehicle motion Python worker.
- `demand/`: trip demand Python worker.
- `metro/`: train operation Python worker.
- `taxi/supply/`: taxi repositioning Python worker.
- `taxi/dispatch/`: order assignment worker, with its separate dispatch protocol.
- `geometry/`: whole-city mirror experiment (distinct from interchange generation).

The general algorithm host recursively discovers JSON manifests under this directory,
excluding `taxi/dispatch`, whose dedicated loader handles its own protocol. Existing
algorithm IDs are unchanged. Python workers remain one-shot JSON processes.

## Interchange capability

The standard lives in `internal/infrastructure/road/interchange/generator.go`:
`Generator = func(context.Context, Input) (Result, error)`. The contract does not
select an implementation or restrict the set of type names. Call `Generate` to
copy inputs, handle cancellation and validate local topology before city assembly.

`interchange.New()` provides the native Go closure. It supports `stack`, `diamond`, `cloverleaf` and `trumpet`; unsupported types explicitly fail. Parameters use the
existing generation.json names in metres and km/h. The native Map3 stack retains
its existing S0..S3 node naming; it is not yet a general multi-stack naming scheme.

`NewProcess(command, directory, timeout)` wraps Python or another executable in the
same closure type. It sends one Input JSON on stdin and reads one Result JSON on
stdout; diagnostics go to stderr. The adapter enforces cancellation, timeout and
output limits. It does not require adding a new type to the infrastructure layer.
Native implementations must cooperate with context cancellation. Every result requires
`geometry_version`; every generated road requires `reference_line`. All four native
algorithms produce XYZ curves directly, using shared spatial compilation and lane
connections. See `docs/road-continuity.md` for runtime profile configuration.

## Data-driven road design

`internal/infrastructure/road/network` defines versioned Plan, Step, Request and
Generator contracts. `experiments/road.NewDesign()` composes rectangular-grid,
road-links, interchange and spatial-roads closures. Placement, direction, ownership,
external roads and route overrides are explicit inputs; the compositor has no
map identity checks or concrete interchange-type branches. An injected interchange
closure can provide new types without changing the application or compositor.

`internal/app/road_design.go` only loads the adjacent generation.json and calls the
network contract. `FacilityLoader` validates the compiled candidate before atomic
publication and caches by design version and source contents. Defaults are chosen
by `example/defaults/startup.json`; preset IDs come from manifests.

`go run ./api/road-build -config <city.json> -output <output.json>` uses the same
closures as runtime; `-check` validates without writing. Existing metro and radio
JSON remain independent data inputs. The former map-specific Python generator and
application generation path have been removed. See `docs/road-design-pipeline.md`.

Run focused capability and cache tests, then package the desktop application.

Other business capabilities can also register native Go closures with
`algorithms.RegisterNative(manifest, capability)` using the existing typed
Request/Response envelope. `Invoke` validates the same response identity for Go
and executable implementations. Native cancellation is cooperative; subprocess
workers support enforced deadlines. Algorithm code stays in its business package.


## Cloverleaf and trumpet

`cloverleaf.go` implements the two-level collector/distributor cloverleaf; `trumpet.go`
implements a rotatable three-arm trumpet. Both use the same `New()` closure and
infrastructure contract. Parameters retain the names in the legacy Map2
`interchange-design.json`; these profiles use metres and metres/second. Trumpet
inputs additionally specify `lane_width`, `deck_height` and `rotation_radians`.
The supplied ID prefixes generated node IDs. Direction labels follow the nearest
cardinal direction after rotation.

`go run ./api/interchange` reads one standard Input JSON and returns Result JSON.
Its `-connections` mode applies the shared Go lane-continuity closure to a composed
city. Offline Python map scripts use `scripts/interchange_bridge.py`, which builds
a temporary native worker once per script execution. The bridge only attaches
facilities to the surrounding city; there are no Python interchange geometry,
profile-validation or lane-wiring implementations left in scripts.

Migration tests compare all five legacy Map2 interchanges against the frozen
Python-produced fixture. `python scripts/test_native_interchange_generation.py`
regenerates Map1, Map2 and Map3 in temporary directories, compares topology and
connections, and verifies that native XYZ control points survive the bridge.
`TestNativeCloverleafTrumpetNetwork` and `TestSpatialArcJets` check native spatial
clearance, grade, curvature and internal C2 continuity in Go. Legacy sampled XY
geometry is intentionally no longer the curve oracle.

Spatial city generation writes explicit `cross_sections` for every road. Per-way overrides use plan-level `cross_sections`; see `docs/road-network-3d.md`. Interchange `center` and input `direction` are XYZ vectors; nonhorizontal direction is explicitly unsupported by the current plan-layout capabilities.
