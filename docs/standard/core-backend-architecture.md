# CORE backend architecture

## Project boundaries

| Project tree | Ownership |
|---|---|
| api/ | File and process adapters, validation, application composition and external entry points. |
| core/ | Domain contracts, infrastructure, operations, scheduling and simulation. |
| experiments/ | Concrete, replaceable algorithm implementations, including road design and interchange layout. |
| desktop/ | Client, rendering and interaction. |
| public/example/ | Input scenes and preset assets. |
| docs/standard/ | Normative interface and architecture documents. |

## CORE package tree

Directories with production Go sources are packages. Intermediate directories such as operations/ group packages.

```text
core/
  algorithms/
    contract/
    experiments/
  communications_scheduling/
  config/
  foundation/
    geometry/
  infrastructure/
    communications/
    metro/
    road/
      compile/
      geometry/
      interchange/
      junction/
      network/
      signals/
  metro_scheduling/
  operations/
    demand/
    journey/
    metro/
    taxi/
      dispatch/
  road_scheduling/
    intersections/
    motion/
    routing/
  simulation/
  utils/
    clone/
    maths/
```

## Package responsibilities and capabilities

Paths below are relative to core/.

| Package | Responsibility and capabilities |
|---|---|
| `algorithms` | Discover and invoke registered algorithms through the host. |
| `algorithms/contract` | Define the request, result and capability contracts shared by algorithm callers and implementations. |
| `algorithms/experiments` | Run algorithm experiments using the host contracts. |
| `communications_scheduling` | Schedule radio service and apply communications policies to the current network state. |
| `config` | Define shared configuration types for city, metro, taxi and communications systems. |
| `foundation` | Own simulation clock, kernel and runtime coordination primitives. |
| `foundation/geometry` | Represent poses used across simulation domains. |
| `infrastructure/communications` | Represent radio infrastructure layouts and site positions. |
| `infrastructure/metro` | Represent track and station layouts, including circular alignments. |
| `infrastructure/road` | Own the road graph, directed ways, spatial sampling, pavement data and graph-scoped derived results. |
| `infrastructure/road/compile` | Adapt the resolved city configuration, sequence road construction and validation, and publish the completed graph. |
| `infrastructure/road/geometry` | Evaluate curves, sample spatial paths and frames, construct connectors and represent pavement surfaces. |
| `infrastructure/road/interchange` | Define interchange generation inputs and results. |
| `infrastructure/road/junction` | Represent junctions, approaches, region boundaries, surfaces and spatial lane connections. |
| `infrastructure/road/network` | Define city design plans, generation steps and the network generator contract. |
| `infrastructure/road/signals` | Represent movements and phases, classify turns, construct signal plans and evaluate controller timing. |
| `metro_scheduling` | Assemble the operational metro network, manage sections and apply train controls during simulation. |
| `operations/demand` | Generate arrivals, select travel modes and dispatch demand events. |
| `operations/journey` | Plan journeys across transport modes using infrastructure and service information. |
| `operations/metro` | Provide metro service configuration, routing, transfers and passenger-facing views. |
| `operations/taxi` | Own taxi orders, vehicle state and service lifecycle transitions. |
| `operations/taxi/dispatch` | Assign taxi service requests through dispatch policies. |
| `road_scheduling` | Advance road users and coordinate lane changes, intersection reservations, routing and taxi operations. |
| `road_scheduling/intersections` | Implement runtime junction scheduling policies including max-pressure decisions. |
| `road_scheduling/motion` | Compute vehicle motion and longitudinal dynamics. |
| `road_scheduling/routing` | Search the lane-connected graph for feasible road routes and return executable steps. |
| `simulation` | Compose facilities and domain schedulers into the world and coordinate simulation phases and communications updates. |
| `utils` | Provide shared low-level helpers such as directed endpoint pairs. |
| `utils/clone` | Detach mutable inputs by copying values. |
| `utils/maths` | Provide scalar, vector, polyline, projection and spatial geometry operations. |

## Road compilation boundary

1. The API reads the [road document](road-protocol.md) and simulation settings separately. The network generator resolves IDs and binds each external way endpoint to its port before constructing geometry.
2. Road geometry code evaluates explicit paths or constructs missing paths against those boundaries. A generator receives the same resolved port frames, effective constraints and facility-specific parameters.
3. Each interchange algorithm produces ordinary nodes, directed ways, lane connections and a port-to-generated-node mapping. The network generator reconnects external roads and removes the anchor from traversable topology. Publish the completed graph only after assembly succeeds.
4. Routing and simulation consume the resulting graph. A route through generated roads must have the same connectivity, length and execution behavior as a route through equivalent authored roads. Provenance can support selection and inspection.
5. The geometry generator owns lane adaptation and geometric infeasibility. Vehicle motion owns acceleration and braking. Signal algorithms own phase generation.

The road API decodes city metadata, road policy and the authored way attributes directly into the types used by the graph. The source document supplies each way ID as its map key. XYZ triples and typed curve segments are adapted at the API boundary. The compiler calls the road model to build ways, junction surfaces and traffic controls. The road model resolves lane movements before phase scheduling. Connector geometry and generated signal phases consume the same movements. Explicit phase inputs retain their declared movement restrictions.

Interchanges stay keyed by ID in the compiled graph. The desktop city view orders them by ID when it constructs the display list.

## Runtime and offline entry points

The application composes the road reader, optional baseline generation steps, interchange expansion and graph compiler in that order. The desktop loader and the offline road builder share this sequence. The desktop loader fingerprints the input files and publishes a new graph after a successful build.

The road scheduler indexes ordinary lane connections. The city inspector derives its preview paths by running that same planner over each facility's roads and external endpoints. Group membership is display metadata. Vehicle routing can cross any number of facility boundaries.

The offline builder accepts road.json. Its output is the expanded compiler input, including generated nodes, directed ways and traffic-control inputs. This intermediate document uses the algorithm process representation. The scene input contract is defined separately in road-protocol.md.
