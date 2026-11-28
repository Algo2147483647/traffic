# Read-only multimodal journey planning

## Implemented boundary

`internal/operations/journey` owns passenger itinerary planning. Infrastructure
owns geometry and legal connectivity; road and metro schedulers own motion and
service execution; the server validates and serves queries; React owns endpoint
selection and displays the returned legs. The query creates no passenger, taxi
order, train or simulation tick. Preview remains frozen.

```
desktop/frontend/components/JourneyPlanner.tsx  Endpoint tools and itinerary summary
desktop/frontend/state/journey.ts              Selection, pending query and result
desktop/frontend/api/journey.ts                HTTP request and stale-response protection
internal/server/server.go              Bounded request and 5 s cancellation
internal/operations/journey/planner.go  Combined graph, costs and shortest path
internal/infrastructure/road           Legal directed lane movements and ramps
internal/infrastructure/metro          Directed tracks, station stops and transfers
```

`POST /api/traffic/route` accepts `origin` and `destination`, each containing
`x`, `y`, and ground `z: 0` in metres. It returns ordered `legs` with mode, label,
estimated seconds and physical XYZ geometry, plus total seconds, algorithm ID
and explicit assumptions. Invalid/nonfinite/out-of-map endpoints and unreachable
requests fail visibly. This service shares the local desktop authentication.

## Search and costs

The initial implementation is deterministic Dijkstra over a combined state graph.
Road vertices distinguish directed way, lane, and entry/exit. Lane changes need
60 m per crossed lane and add 2 s per lane; connectors come only from existing
allowed lane connections. Interchanges expand through real internal lanes: two
roads crossing in plan are never linked without an explicit connector. This
query currently searches the expanded graph; the existing vehicle hierarchical
planner remains unchanged. A later contraction adapter must preserve these costs
and expand its chosen paths before returning a result.

Road legs mean taxi service, not a private vehicle that travels with a passenger
onto a train. Each pickup adds 120 s, roads use physical speed limits and signals
add 15 s. Boarding after leaving metro is another pickup. This is availability-
independent planning, not an order reservation or a guaranteed taxi.

Metro vertices distinguish station platform from each direction's onboard state.
Boarding adds half the preset headway; staying onboard does not pay again. Each
interstation ride includes 1 m/s² acceleration/deceleration, the preset maximum
speed and dwell. Transfers use explicit transfer pairs and their durations, then
charge boarding wait again. Geometry samples the appropriate physical track and
station chainages, including circular wrapping and reverse tracks.

Ground access uses a 1500 m radius and the nearest eight accessible ground lane
endpoints for boarding/alighting independently. Walk links use 1.4 m/s straight-
line estimates. Station entry/exit adds 60 s plus vertical distance / 0.7 m/s.
This is a declared approximation until sidewalks, entrances and obstacle-aware
pedestrian routing exist. No invented link joins elevated ramps to the ground.
The optimality claim is minimum estimated time on this bounded model, not a
global real-world optimum. Preset metro service parameters are used; current
runtime timetable edits, congestion, train capacity and actual taxi positions
are not inputs to this first read-only planner.

## Evolution

1. Cache the immutable topology by revision; invalidate when facilities change.
   Keep query weights separate from topology. Requests already use an immutable
   graph reference and do not hold the simulation lock during search.
2. Add a walking graph with real station/curb entrances; replace estimated access
   arcs before using the itinerary to create operational passenger tasks.
3. Supply immutable road-cost and service-calendar snapshots from schedulers.
   Use time-dependent FIFO Dijkstra or a transit-round algorithm when actual
   departure times replace expected waiting. Include crowding and capacity only
   when reservations/boarding failure semantics exist.
4. Register interchangeable itinerary solvers under the algorithm platform.
   Validate returned lane connectivity, transfer permissions, cost sums and
   geometry; enforce cancellation and fall back to this baseline. Do not let
   experimental solvers mutate infrastructure or dispatch vehicles.
5. Commit accepted itineraries through operations as ordered walking, taxi and
   metro tasks; preserve the existing one-active-order-per-taxi restriction and
   verify passenger/task conservation. This query does not yet perform that step.

## Preview presentation

Preview uses full-strength road markings and metro colours. Yellow thin curves
show the deduplicated union of every permitted lane connector across phases,
including free-flow connections. They are topology, not simultaneously green
movements. Selected journey legs use cyan roads, pink metro and dashed yellow
walking/transfers; height slicing remains physical. A/B markers identify the
chosen ground endpoints. The lower-left tool accepts map clicks or metre inputs.
