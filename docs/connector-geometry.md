# Shared road and junction geometry

Road center curves and cross sections define each junction mouth in XYZ. The junction compiler constructs a smooth local chart from those mouth positions, normals and curvature jets. Road mesh vertices, junction mesh vertices and connector paths are geometry consumers; triangles never provide heights to the connector solver.

`geometry.Surface` evaluates a local 3D chart with analytic first and second derivatives. Finite mouth Hermite jets are blended with C2 weights. A connector is `S(u(t), v(t))`, with quintic guide curves and analytic chain-rule differentiation. The composed spatial path is generally not itself a polynomial Bezier. Internal guide joins share first and second derivatives, giving C2/G2 spatial joins for regular curves. Road-mouth curvature is estimated from sampled road geometry; this is distinct from algebraic continuity between connector spans.

Connector selection minimizes bending and curvature variation over feasible candidates, with tangent-handle refinement. Most paths use one span; a shared-derivative two-span candidate is used when needed. It does not follow triangle corridors. Curbs use quintic handles constrained independently in the local chart, preventing long branch handles from pulling the outside curb across through lanes. Straight planar paths and planar meshes retain their exact minimal representation.

`connector_constraints` includes `sample_spacing_m` (API default 0.5), optional `max_grade` and `min_radius_m`. There is no surface fitting tolerance. Curve positions are evaluations of the same surface used to tessellate pavement. Tessellation is a rendering approximation, not a geometric acceptance allowance. Containment and grade/radius feasibility use sampled checks, not a continuous proof or vehicle swept-volume guarantee.

`road/signals` owns phases and conflict calculations. Its read-only adapter queries the same connector geometry used by driving. Geometry does not depend on signals or experiments injection.
