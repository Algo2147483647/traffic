# Core / API boundary audit

The machine-readable inventory lists every Go file under core, including tests. Production imports are guarded against API/desktop/experiments, JSON encoding, filesystem/process access, HTTP and CLI flags.

## Outer ownership

- api/road: city documents, XYZ schema adaptation, referenced facility loading, preset discovery, configured planner composition, normalized graph input and explicit phase defaults.
- api/metro and api/communications: file/JSON loading, schema checks and supplied layout defaults.
- api/network: strict design decoding into typed capability inputs.
- api/protocol/config: city, road, simulation, taxi and metro input defaults.
- api/protocol/control: command fields, normalization and state-derived request defaults before queueing.
- api/algorithms: external manifests, working directories, executable invocation, serialization and result adapters.
- api/dispatch: subprocess dispatch Policy implementation.

## Domain ownership

Core receives ordinary Go values and injected capabilities. It retains topology and lane connectivity, generated traffic planning, collision/clearance constraints, physical parameter invariants, cancellation and sampling budgets, revision freshness and entity/result matching. A non-mutating rejection of an impossible domain state is not a protocol conversion. Generated signal phase timing is a computation; defaults for supplied phases are applied by API.

Core no longer starts processes, loads manifests/maps, parses JSON, repairs taxi/metro input defaults or uses JSON serialization to copy values. The pure clone utility isolates mutable inputs while preserving Go function capabilities. API result adapters implement the core ResultReader interface; core has no JSON implementation.

Sampling spacing is rejected when invalid rather than silently clamped. Degenerate curves, zero tangents and discontinuous segments remain domain errors.

## Verification scope

Compile all Go packages and test sources. Run targeted API/worker/default/registry and Map3 geometry/atomicity/boundary tests, plus packaged desktop smoke. Full historical regression is deferred. Tests referencing previously removed legacy maps still require fixture replacement; fixture readers in test-only files are not runtime code.

## Independent facilities and XYZ

Road configuration and Graph contain no metro/radio layouts or filenames. `preset.json` is the application manifest; road, metro and communications JSON are independent inputs. FacilityLoader assembles immutable facilities, and simulation owns their coordination. Journey planning receives road and metro separately; its cache includes the metro identity. Metro-only changes preserve the compiled road revision. World queries capture one road revision before choosing its associated facilities.

All physical positions use maths.Vec3. Independent elevation fields and Layer-to-Z conversion are removed. Layer is metadata. Closest-point queries use XYZ dot products. Explicit XY helpers are reserved for planar projections. API owns radio/metro layout validation, topology input references, scalar defaults and command validation. Core retains computation failures, topology/clearance results and live occupancy constraints. Repeated full curve precompilation was removed.
