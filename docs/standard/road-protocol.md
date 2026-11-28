# Road scene input contract

The scene file is road.json. Coordinates and lengths use metres, speed uses m/s, angles below use degrees. A Vec3 is an array of three finite numbers [x, y, z], with Z up. All three entity collections are JSON objects keyed by unique identifiers. References use those keys.

## Document fields

| Path | Type | Meaning |
|---|---|---|
| settings.spatial_constraints.max_grade | number | Maximum absolute rise divided by horizontal run; 0.1 means 10%. |
| settings.spatial_constraints.min_radius_m | number | Minimum permitted curve radius. |
| settings.spatial_constraints.min_clearance_m | number | Required clear separation at crossings. |
| settings.spatial_constraints.deck_thickness_m | number | Deck thickness used in clearance calculations. |
| settings.driving_side | right or left | Traffic handedness. |
| settings.bounds | object | min_x, min_y, max_x, max_y in world coordinates. |
| settings.movement_rules.through_tolerance_degrees | number | Maximum absolute horizontal heading change classified as through; default 40. |
| settings.movement_rules.u_turn_tolerance_degrees | number | Maximum deviation from a 180-degree reversal classified as a U-turn; default 35. Classification applies to existing connections. |
| intersections | map of intersection | Ordinary nodes and one expansion anchor per interchange. |
| ways | map of way | Directed external roads. |
| interchanges | map of interchange | Generation tasks; an empty object specifies no facilities. |

Simulation settings belong in simulation.json. The optional generation.json describes baseline authoring steps such as grids and ordinary road links. Global road constraints and interchange generation belong to road.json.

## Intersection and way fields

| Object | Field | Contract |
|---|---|---|
| Intersection | position | Required Vec3. Ordinary road endpoint or interchange layout origin. |
| Intersection | name | Optional display name. |
| Intersection | interchanges | Optional single interchange ID. Each facility has exactly one referring anchor. |
| Way | from, to | Required intersection IDs in travel order. Either endpoint may refer to an anchor. |
| Way | name | Optional display name. |
| Way | lanes, lane_width | Positive integer lane count and positive uniform width per lane. |
| Way | speed_limit | Positive speed limit. |
| Way | curvilinear_geometry | Optional ordered array of curve segments. An explicit path is authoritative; omission requests path generation. |

A segment has a type and a controls array of Vec3. A line has exactly two endpoints. A bezier has two to six ordered control points. For n+1 points the degree is n. Adjacent segments must meet. Length is the sum of three-dimensional segment arc lengths (endpoint distance for a line, integral of the derivative magnitude for a Bezier curve).

At an ordinary node the curve meets intersection.position. At an anchor it meets the bound port position and travel tangent. This applies independently at both ends. Report inconsistent explicit geometry; compute omitted geometry using the resolved boundary conditions. Road lengths are derived after geometry is complete.

## Interchange and port fields

| Object | Field | Contract |
|---|---|---|
| Interchange | type | stack, diamond, trumpet or cloverleaf. Selects the generator. |
| Interchange | name | Optional display name. |
| Interchange | speed_limit | Uniform internal speed limit. |
| Interchange | ports | Array of physical interfaces. Bind each incident external way endpoint exactly once. |
| Interchange | geometry_params | Optional open object interpreted by the generator. Shared constraints inherit individually from settings.spatial_constraints; explicit local values take precedence. |
| Port | way | External way ID. At this anchor way.to identifies an entrance; way.from identifies an exit. |
| Port | position | Exact carriageway centre at the seam, Vec3. |
| Port | direction | Unit tangent in vehicle travel direction. |
| Port | up | Unit road-surface normal perpendicular to direction; supports grade and banking. |
| Port | approach_reach | Available 3D arc length measured inward from the port on the facility side. |
| Port | lanes, lane_width | Target lane count and per-lane width at the internal end of the adaptation section. The external end matches the way. |

For example, this entrance receives west_in and provides 120 m to reach six internal lanes:

```json
{"way":"west_in","position":[-250,8,5],"direction":[1,0,0],"up":[0,0,1],"approach_reach":120,"lanes":6,"lane_width":3.5}
```

The generator creates merges, splits, ordinary ways and lane connections within the adaptation section. Reject missing or duplicate bindings, unknown references, incompatible frames and infeasible geometry. Identify the facility, way and offending boundary where applicable. Vehicles adjust speed within their acceleration and braking limits; residual speed differences are handled by simulation. Signals and internal paths are generated.

## Minimal ordinary road example

```json
{
  "settings": {
    "spatial_constraints":{"max_grade":0.1,"min_radius_m":50,"min_clearance_m":3.8,"deck_thickness_m":0.8},
    "driving_side":"right",
    "bounds":{"min_x":-100,"min_y":-100,"max_x":200,"max_y":100},
    "movement_rules":{"through_tolerance_degrees":40,"u_turn_tolerance_degrees":35}
  },
  "intersections":{"A":{"position":[0,0,0]},"B":{"position":[100,0,0]}},
  "ways":{"AB":{"from":"A","to":"B","lanes":2,"lane_width":3.5,"speed_limit":16.67,
    "curvilinear_geometry":[{"type":"line","controls":[[0,0,0],[100,0,0]]}]}},
  "interchanges":{}
}
```

For an interchange, an anchor entry such as {"position":[0,0,5],"interchanges":"J0"} refers to interchanges.J0. An exit way whose from is that anchor starts at its own port and is reconnected to the generated exit node. The anchor must not remain as a shortcut between ports.


## Generator interfaces

| Type | Directed ports | Generated topology |
|---|---|---|
| stack | Four entrances and four exits | Separate through carriageways and directional ramps between them. |
| cloverleaf | Four entrances and four exits | Through carriageways, collector-distributor roads, loop ramps and direct ramps. |
| trumpet | Three entrances and three exits | A continuous mainline, a terminating branch, a loop and directional connections. |
| diamond | Four entrances and four exits | Two mainline directions, paired on/off ramps, two terminals and a two-way cross street. |

Port order carries no meaning. A directed way between two interchange anchors binds separately at each end. For the four-direction layouts the generator orders incoming travel tangents cyclically and pairs them with outgoing directions. The scene supplies no compass labels.

The adaptation section lies inside the interchange. Its external cross section matches the bound way. Its internal cross section comes from the port. The speed target interpolates between the external and internal limits by distance along the section. A split or merge inside the section handles different lane counts.

The four shared geometry constraints can be overridden per facility. For a diamond, optional geometry_params.mainline_way identifies an incoming mainline way when lane counts and reach alone would select the wrong axis. Without it the generator selects the widest incoming approach by lane count and breaks ties by distance from the anchor, then by way ID. The cloverleaf also uses collector_lanes for the collector-distributor lane count. Geometric infeasibility fails generation. A vehicle that needs more distance to reach a speed target continues adjusting in simulation.

Optional way fields trip_access and demand_weight control eligibility and relative weight for trip generation. They do not change road geometry.

### Interchange port markings and internal geometry

A white dashed line marks each external port across the bound way's carriageway. Its centre is the configured port position. The road-surface normal and travel tangent determine the transverse direction. The marking precedes the internal adaptation section.

A diamond cross street links the directed terminal mouths. Each carriageway starts with its entrance port's lane count and width and follows the two mouths' positions and tangents. Any lane-count change at the receiving terminal belongs to that junction.

For a trumpet, optional numeric fields in geometry_params select right-turn attachment stations in metres. right_turn_mainline_station_m controls the mainline split and merge. right_turn_branch_station_m controls the corresponding branch junctions shared with the other ramps. Both distances are measured in the generator's local layout frame from the anchor. Ports continue to fix the external interfaces. Omitted values are derived from road dimensions and the required elevation transition. The loop and semi-direct ramp retain their own mainline stations. The generated geometry must satisfy the configured radius, grade and clearance limits.
