# Business algorithm capabilities

Algorithms are grouped by business, not by language:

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
Native implementations must cooperate with context cancellation.

## Map3 runtime

`internal/app/map3.go` composes the capability. With `runtime_interchanges: true`
in adjacent generation.json, startup regenerates the central stack and 12 diamonds
from current parameters. Ground crossroad connections and their full itineraries
are retained by the city assembler; the closure computes lane continuity using the supplied boundary ways. Metro, communications and the surrounding road grid remain
file-backed. Invalid results abort loading rather than falling back silently.

Changing Map3 generation parameters requires restarting the app. There is no live
replacement of occupied roads. The existing road.json remains a boundary/city
fixture and migration oracle; runtime ignores its generated ramp geometry.

The whole candidate passes road.BuildGraph before use. Validation currently covers
identity, finite geometry, local route continuity, boundary preservation and normal
road graph checks; it does not certify civil-engineering design constraints such as
pavement-envelope clearance, maximum grade or minimum turning radius.

Run `go test ./...`, then `npm run desktop:test` and `npm run desktop:update`.
The latter rebuilds the executable, copies the business worker directories and
refreshes the root Traffic.lnk shortcut and legacy traffic.exe.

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

`go run ./cmd/interchange` reads one standard Input JSON and returns Result JSON.
Its `-connections` mode applies the shared Go lane-continuity closure to a composed
city. Offline Python map scripts use `scripts/interchange_bridge.py`, which builds
a temporary native worker once per script execution. The bridge only attaches
facilities to the surrounding city; there are no Python interchange geometry,
profile-validation or lane-wiring implementations left in scripts.

Migration tests compare all five legacy Map2 interchanges against the frozen
Python-produced fixture. `python scripts/test_native_interchange_generation.py`
regenerates Map1, Map2 and Map3 in temporary directories, compares geometry and
connections, and runs tangency/clearance/curvature checks on regenerated Map2.
