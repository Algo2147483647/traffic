# Static facility revisions and caches

A successful `road.BuildGraph` creates an immutable Graph with a process-local
TopologyVersion. Runtime vehicle positions, signal execution and simulation
reset counters do not change this compiled version. Publish a new graph when
facility parameters or topology change; do not modify a published Graph or its
Metro/Communications layouts in place.

## Loading and refresh

`app.FacilityLoader` owns the session's presets. `Load` and `Config` reuse an
already loaded entry without disk IO, decoding, interchange generation or graph
compilation. Preset discovery uses this loader, including the initially selected
preset, so the same city is not loaded a second time during startup.

`Reload` is the explicit file/parameter refresh boundary. It snapshots road.json,
its referenced metro and communications files, and adjacent generation.json.
Canonical JSON content fingerprints ignore whitespace/object-key ordering.
Unchanged inputs retain the same graph and caches; changed inputs are generated,
validated and compiled into a new version. A failed refresh leaves the previous
entry usable. Refresh reads content rather than trusting file timestamps.

This is an in-memory session cache, not a file watcher or persistent disk cache.
The desktop currently loads these files at startup; editing a file still requires
restart unless a caller explicitly uses Reload and applies the returned graph.
No new live replacement of occupied roads is introduced.

## Derived data

`road.Derived` stores lazy results on the owning Graph, coalesces concurrent builds,
and discards failed/cancelled builds. Cached data has the same lifetime as that
revision, avoiding global maps that retain obsolete cities.

- Sorted road/intersection indexes: sort once, return detached slice headers.
- Interchange macro projections: extract once, return detached ports/IDs.
- Journey planning: compile road lanes, metro tracks/transfers, fixed boarding
  costs, station access and walking edges once. Each query adds only origin and
  destination connections using a copy-on-write overlay, then runs Dijkstra.
  Returned geometry is copied so callers cannot corrupt the static cache.

Costs remain the documented static assumptions. Live congestion, taxi availability
and runtime timetable changes are not silently folded into this cache. Changing
those planning assumptions requires a new compiled input revision.

External geometry/phase planners are validated by their owning BuildGraph call;
the redundant nested full graph compilation has been removed.

## Focused validation

Cache tests cover concurrent reuse, failed-build retry, request/result isolation,
preset load deduplication, generation-parameter and metro-dependency invalidation,
unchanged/format-only refreshes, and preservation of the previous valid revision.
No full regression suite is required for this change's local validation.
