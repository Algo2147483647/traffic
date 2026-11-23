# Building infrastructure design

Status: proposed architecture and implementation sequence. No empty buildings package or placeholder runtime is created by this design.

## Ownership

Add `internal/infrastructure/buildings` alongside road, metro and communications. It owns static geometry, parcel/building identity, entrances, materials, validation and spatial lookup. Buildings are infrastructure, not a communications-specific effect or frontend-only decoration.

Proposed responsibility tree (create files only when their behavior is implemented):

- `layout.go`: JSON schema and immutable building/parcel records.
- `geometry.go`: polygon rings/holes, extrusion, roof and basement volumes; metre-based bounds.
- `validation.go`: self-intersection, nonfinite coordinates, duplicate IDs, entrance placement and protected-corridor conflicts.
- `index.go`: spatial broad-phase lookup and exact segment/volume intersections.
- `generation/`: reproducible parcel subdivision, setbacks, footprints, height and entrance placement.

Generator registration and experiments belong to `internal/algorithms` and `internal/algorithms/experiments`; road routing remains in road scheduling. The buildings package must not import traffic, metro or radio schedulers. World composition supplies shared static facilities to the consumers.

## Data contract

Use local metres with the existing X-east/Y-south/Z-up convention. Persist all scenario inputs under `example/Map3/buildings-generation.json` and generated facilities under `example/Map3/buildings.json`, loaded through the real preset manifest. Proposed fields:

- Schema version, coordinate system, generation seed, generator/version and source-network revision/hash.
- Parcel ID and buildable polygon with optional holes.
- Building ID, parcel ID, footprint rings, base elevation, height, basement depth, roof type and explicit material IDs.
- Pedestrian entrances, vehicle access points and service access, each with position/elevation and its explicit road or sidewalk connection.
- Optional floor count and use category. Floor count is descriptive; physical height is authoritative.

Geometry defines occupied volumes. Material names do not imply radio attenuation: model-specific numeric properties, units and provenance must be supplied separately. Generation must be idempotent for the same seed, parameters and facility revision; stable IDs preserve selection and comparison.

## Generation procedure

1. Derive candidate ground parcels from the planar surface-road network, with an explicit map boundary. An elevated road is not automatically a ground block boundary.
2. Reserve pavement, shoulders, junction envelopes, ramps, station entrances, utility sites and explicit safety/setback corridors. Test 3D collisions as well as footprint overlap: an apparently empty ground polygon may intersect a bridge or tunnel volume.
3. Subdivide buildable parcels using configured lot dimensions and use/height distributions. Reject slivers and invalid polygons; do not silently repair geometry into unrelated shapes.
4. Apply setbacks, place one or more footprints and create extruded volumes. Start with flat roofs and optional courtyards; add roof meshes and complex facades only when a consumer needs them.
5. Place accessible entrances and connect them to reachable walking/road access. Require an explicit pedestrian passage beneath a bridge; geometric clearance alone does not authorize building there.
6. Validate reserved-space clearance, ground/roof/basement bounds, entrance reachability and stable IDs, then publish the JSON plus a generation report. Failed buildings should report why they were rejected.

The 500 m grid creates large blocks; parcel subdivision is necessary before placing individual buildings. A single solid box per road cell would produce an unrealistic city and block walking paths.

## Consumers

Frontend: consume simplified footprints and heights. A selected height slice intersects each occupied volume; basement and above-ground portions appear in their physical slices. Use muted grey massing and level-of-detail culling so roads, metro and selected routes remain readable. Buildings must be selectable to inspect height, use, entrances and material assumptions.

Road/operations: building entrances may become real trip endpoints only after pedestrian obstacle handling and connection checks exist. Do not enable building-based demand while the current straight-line walking behavior would send people through walls. Walking navigation and taxi pickup points belong in their operating/motion domains, not in the static geometry package.

Communications: query the same 3D geometry to classify unobstructed/obstructed links and wall/volume intersections. The radio runtime owns LOS/NLOS and penetration-loss calculations. Start with validated line-of-sight and explicit wall/material attenuation assumptions; do not claim diffraction, reflection or ray tracing until they are implemented and checked. Static geometry indexing can be cached; moving-link results need geometry-revision-aware invalidation. When Traffic view disables radio execution, radio obstruction queries must also stop.

## Execution sequence and acceptance

1. Static geometry and JSON integration: generate one real district in Map 3, validate all volumes/corridors and render selectable, height-sliced buildings. Deliver deterministic regeneration and rejection reports.
2. Pedestrian connectivity: implement obstacle-aware walking paths and reachable entrances; then enable building-driven origins/destinations and curb pickup. Verify no wall crossings and transport task/person conservation.
3. Radio obstruction: integrate LOS and explicit penetration loss, validate a single wall, multiple walls, roof clearance and bridge/tunnel separation against analytic fixtures. Verify disabling radio suppresses every geometry query.
4. General generator experiments: register interchangeable algorithms, enforce output validation/timeouts, compare seeds and export reproducible geometry/transport/radio metrics.

Performance checks should count candidate volumes and exact intersection tests and report tick time with buildings/radio enabled and disabled. A faster picture alone is not evidence that geometric simulation work stopped.
