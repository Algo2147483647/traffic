# Map 3: metropolitan lattice and directional stack

## Preset and reproducibility

`example/Map3/preset.json` exposes `preset-3` through the existing directory loader. Road, metro and communications facilities are actual JSON sidecars, not a frontend overlay. `generation.json` is a road-design/v1 capability plan; run `go run ./api/road-build -config example/Map3/road.json -output <output.json>` to compile roads through the same path as runtime. Metro and communications remain independent JSON inputs. Map 3 is the only selectable and packaged preset. Historical maps are isolated in `internal/testdata/legacy_maps` for regression tests. Map 3 owns its generation materials under `example/Map3/materials`.

## Roads

The ground core spans -6,000 to +6,000 m on both axes. Streets use 1,000 m spacing. Streets at multiples of 2,000 m have four lanes per direction; the remaining streets have two. The 500 m tier and its two-way two-lane roads have been removed. Coincident streets are emitted once at their highest tier. Ground streets cross below the raised axes, without graph connections at those crossings. There are no ground longitudinal duplicates directly under the principal axes.

The four principal axes have four lanes per direction at +5 m. Their crossings with the 2 km grid at 2, 4 and 6 km now contain twelve complete conventional diamond interchanges. Each has two continuous directional mainlines, four one-way ramps and two signalized terminals on the actual ground crossroad. The crossroad passes continuously under the mainline at 0 m; highway traffic never passes through a signal. Both directions of the crossroad can enter and leave both highway directions, represented by twelve route records per interchange.

Each diamond has 400 m approach limits on either side of its crossing, ramp split/merge stations at 280 m, and crossroad terminals 200 m apart. Mainlines retain 60 km/h and ramps use 40 km/h. At the outer 6 km crossings, the last 400 m of mainline provide interchange termination, so the actual mainline ends are at 6.4 km. The ground grid remains 12 x 12 km. The 1 km streets have no highway access. Elevated roads and ramps exclude pedestrian trip entry/exit.

The selected type follows the [TxDOT description of conventional diamond interchanges](https://www.txdot.gov/manuals/des/rdw/chapter-15-grade-separations-and-interchanges-/15-3-types-of-interchanges/15-3-2-four-leg-interchanges.html): continuous freeway with turning conflicts controlled at the minor-road terminals. This differs from the fully directional central system interchange.

## Central full directional stack

`experiments/interchange/generator.go` implements a reusable four-arm directional stack compiler. The catalogue now marks `stack` implemented. Twelve route records cover each incoming arm to the other three outgoing arms. Eight directional boundary ports preserve macro routing, and all routes expand to actual roads and lane connectors.

The east-west through carriageways occupy +5 m, north-south +10 m. The two pairs of opposing left-turn ramps occupy +15 and +20 m. Right turns remain at +5 m. All approaches return to +5 m at the external ports. Left turns use direct curved ramps, with no 270-degree loops or cloverleaf weaving segment. Sampling uses tangent cubic curves and the runtime's smooth elevation interpolation. The portal station is 850 m from the origin; right-turn curve station 550 m; left-turn curve station 350 m. The total entry-to-entry footprint is therefore 1.7 km, reduced from 2.8 km. Mainlines use 60 km/h and ramps 40 km/h. The sampled central ramps have a minimum centreline radius of approximately 260 m and maximum smooth longitudinal grade of 4.45%.

Free-flow means no crossing at the same elevation and no signal in an advertised central movement. Merging and diverging are still physical operations, subject to gap acceptance and vehicle safety. It does not mean vehicles can occupy the same receiving lane simultaneously.

`python scripts/check_map3_crossings.py` checks independent central road centreline intersections using actual sampled chainage and smooth height interpolation. The current layout has 32 planar intersections, all separated vertically by at least 5 m. The road runtime test drives all twelve movements to completion with real connectors. This is a simulation geometry specification, not an engineering construction drawing or pavement-envelope clearance certification.

## Metro

Station circles have radius 1,024 m and use triangular close packing: basis vectors (2,048, 0) and (1,024, 1,773.620...) m. The centre is a station at (0,0). A complete five-ring hexagonal boundary contains 91 physical stations and covers the entire 12 x 12 km road core. The station footprint is approximately 20.48 x 17.736 km; this deliberate margin keeps boundary stations on three usable lines.

Three straight-line families at 0, 60 and 120 degrees produce 33 lines. Every physical station has a stop on all three families and three explicit pairwise transfer links: 273 transfer links in total. Existing journey planning, timed transfer walking, train boarding/alighting, capacities and fleet timetables execute those links. Families use elevations -50, -60 and -70 m, so tracks from different families are separated. Parallel lines share the family's elevation. Existing terminal-loop geometry connects the two directional tracks on each line; six-car A-type train dimensions are retained.

## Communications

739 sites with three sectors each use circle close packing of radius 256 m, centred on (0,0), extending beyond the road boundary. Nearest-site distance is 512 m; row pitch is sqrt(3) x 256 m. The new `circle-close-packed` declaration is validated independently from the existing `hex-pointy` coverage lattice, which remains unchanged in Map 1.

Tangent circles leave small uncovered gaps; 256 m remains the actual association radius. The preset uses the existing queue-driven downlink model with co-channel interference, SINR, fair bandwidth, throughput and resource utilization. Underground passengers remain outside the outdoor propagation model. No coverage or underground link is fabricated to hide those limits.

## Verification

Focused checks cover preset loading, road tiers, allowed axis access stations, twelve executable stack movements, macro-to-lane routing expansion, all metro transfer links and an end-to-end ride/transfer journey with passenger conservation. The desktop backend test switches to Map 3 and checks its live metro and communications data; packaged UI smoke selects Map 3 through the normal settings control.


## Interchange extent versus bridge span

The previous 2.8 km figure described the complete approach-to-approach interchange extent. It was not a single unsupported bridge span; this simulator does not model bridge supports. Large real projects can cover several kilometres: the [High Five project supplier record](https://www.chrysoinc.com/references/high-five-interchange/) reports 5.5 km east-west and 3.9 km north-south across the project and 43 bridges. That project extent is not a universal standard interchange size.

The compact revision is a scenario design choice for the 60 km/h road network and its 2 km crossing spacing. [FHWA guidance](https://highways.dot.gov/field-offices/missouri/interchange-design-promptlist) treats ramp spacing, grades, curvature and sight distance as related design checks. Matching a catalogue silhouette or a footprint alone does not certify an engineering design.

## Metro presentation

All 33 lines receive deterministic individual hues and varied brightness. Three line-family patterns (solid, dashed and dotted identity ribbons) supplement colour. Physical tunnel boundaries remain continuous and retain metre-based widths; trains and station inspector headings use the same line identity.

Final validation (2026-11-22): full Go suite, go vet, ten desktop tests and packaged Electron smoke passed. The package contains only Map3. Central and diamond advertised movements were driven to completion; all twelve diamond catalogues passed connector checks. That revision had 764 road nodes and 2,508 directed ways. Overview labels are suppressed until zoomed in to avoid overlapping line/train/interchange names.


2026-11-24: Removing the 500 m grid tier leaves 308 nodes and 780 directed ways. Diamond crossroad connections now use the configured grid step (1,000 m); their internal ramp geometry and mainline portals are unchanged. Metro and communications JSON hashes are unchanged.
