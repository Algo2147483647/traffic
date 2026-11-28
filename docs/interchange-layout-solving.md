# Interchange layout solving

External interchange input contains `conditions`, fixed `ports`, spatial constraints and identity/type. Conditions specify boundary reach, carriageway spacing, lane dimensions, design speed and orientation. They do not specify split stations, loop radii, bridge transition stations or Bezier controls. JSON `parameters` is rejected. Archived fixture adapters exist only in test files.

The generator derives nominal dimensions from radius, grade and clearance limits. Each stack or cloverleaf carriageway has its own axis from its boundary ports. A cloverleaf ramp uses both collector tangents and its actual endpoints. Trumpet and diamond frames use the retained boundary anchors. Without supplied ports the generator uses the nominal approach geometry. Final alignments are compiled and assessed before acceptance.

The API owns input validation/defaults. The core defines the contract and `AssessFacility`, which compiles static road sections and junction surfaces without simulation or signal planning, then applies the existing width-aware road envelope and junction facet clearance audits. Experiments owns candidate generation/selection. The network composition layer supplies the region capability and fixed external interfaces. Map3 contains no execution branch.

`solved_layout` is generated diagnostic output, not input. `layout` metrics travel with generated interchange results and city facilities. Area means the axis-aligned envelope of ramp pavement, not land acquisition area or a union of pavement polygons.

The API disk cache keys include the geometry version. Historical measurements below describe the previous generator.

Measured Map3 comparison with the previous generated road geometry:

| Facility | Ramp envelope before / after (m2) | Ramp length before / after (m) |
|---|---:|---:|
| Central stack | 2,901,912 / 1,090,197 | 12,590 / 7,896 |
| Each boundary trumpet | 1,148,525 / 730,067 | 3,406 / 3,209 |
| Each interior diamond | 120,589 / 73,972 | 1,590 / 854 |

Full static network audit: 804 roads, minimum clearance 4.2 m, maximum grade 0.0910602, minimum radius 50.0459 m. These are software checks, not engineering certification. Full regression was intentionally deferred.
