package interchange

import (
	"fmt"
	"math"
	"traffic/core/infrastructure/road/geometry"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/utils/maths"
)

func validateTrumpet(params map[string]float64) error {
	if err := positive(params,
		"loop_radius", "carriageway_offset", "sample_spacing", "mainline_station", "mainline_portal", "branch_station", "branch_portal", "bridge_start", "right_control_x", "right_control_y", "lane_width", "deck_height",
	); err != nil {
		return err
	}
	rotation := params["rotation_radians"]
	if math.IsNaN(rotation) || math.IsInf(rotation, 0) {
		return fmt.Errorf("invalid rotation")
	}
	if !(params["mainline_portal"] > params["mainline_station"] &&
		params["mainline_station"] > params["loop_radius"]+params["carriageway_offset"] &&
		params["branch_portal"] > params["branch_station"] &&
		params["branch_station"] > params["bridge_start"]) {
		return fmt.Errorf("invalid trumpet profile")
	}
	if math.Max(params["mainline_portal"], params["branch_portal"])/params["sample_spacing"] > 10000 {
		return fmt.Errorf("sampling budget exceeded")
	}
	return nil
}

// Widen parallel approaches through a lateral shift so their pavement stays apart.
// A quintic smoothstep has a peak slope of 1.875 times its average. The two
// middle Bernstein controls contribute 0.625 at the midpoint.
func widenApproach(curve geometry.Curve, along, outward maths.Vec3, offset float64) {
	delta := curve.Controls[5].Sub(curve.Controls[0])
	run := math.Abs(delta.Dot(along))
	if run == 0 {
		return
	}
	slope := 1.875 * delta.Dot(outward) / run
	shift := outward.Mul(offset * (math.Hypot(1, slope) - 1) / .625)
	for _, i := range []int{2, 3} {
		curve.Controls[i] = curve.Controls[i].Add(shift)
	}
}

// Anchor the crossing to the A carriageway and the longitudinal station of C.
func alignTrumpet(in contract.Input) contract.Input {
	axis := v(math.Cos(in.Conditions.Rotation), math.Sin(in.Conditions.Rotation))
	ends := make(map[string]maths.Vec3, len(in.Ports))
	for _, port := range in.Ports {
		ends[port.ID] = port.Position
	}
	midpoint := func(arm string) (maths.Vec3, bool) {
		entry, a := ends[in.ID+"_"+arm+"_in"]
		exit, b := ends[in.ID+"_"+arm+"_out"]
		return entry.Add(exit).Mul(.5), a && b
	}
	a, okA := midpoint("W")
	b, okB := midpoint("E")
	c, okC := midpoint("S")
	span := b.Sub(a)
	length := span.Dot(axis)
	if !okA || !okB || !okC || length <= 0 {
		return in
	}
	station := c.Sub(a).Dot(axis)
	center := a.Add(axis.Mul(station))
	center.Z = in.Center.Z
	in.Center = center
	return in
}

// trumpet builds the local W-E mainline and south branch, then maps them to
// the supplied boundary ports. Node tags remain stable output identifiers.
func (b *builder) trumpet() {
	params := b.in.Parameters
	lanes := int(params["mainline_lanes"])
	if lanes == 0 {
		lanes = 3
	}
	loopRadius := params["loop_radius"]
	carriagewayOffset := params["carriageway_offset"]
	mainlineStation := params["mainline_station"]
	mainlinePortal := params["mainline_portal"]
	branchPortal := params["branch_portal"]
	rotation := params["rotation_radians"]
	origin := b.in.Center.XY()
	mouths := map[string]maths.Vec3{}
	for _, port := range b.in.Ports {
		mouths[port.ID] = port.Position.XY()
	}
	axis := v(math.Cos(rotation), math.Sin(rotation))
	branchAxis := v(-axis.Y, axis.X)
	toWorld := func(point maths.Vec3) maths.Vec3 { return rotate(point, rotation, origin) }
	// Each directed port fixes its own longitudinal station.
	portStation := func(tag string, fallback float64) float64 {
		for _, mouth := range b.in.Ports {
			if mouth.ID == b.in.ID+"_"+tag {
				return mouth.Position.Sub(b.in.Center).Dot(v(math.Cos(rotation), math.Sin(rotation)))
			}
		}
		return fallback
	}
	westSouth, southEast, eastSouth, southWest := toWorld, toWorld, toWorld, toWorld
	addNode := func(tag string, x, y float64, layer int) string {
		id := b.in.ID + "_" + tag
		position := toWorld(v(x, y))
		if mouth, ok := mouths[id]; ok {
			position = mouth
		}
		return b.profileNode(id, position, layer)
	}

	// Boundary ports and split/merge points. Layer 1 is the bridge deck.
	westIn := addNode("W_in", portStation("W_in", -mainlinePortal), carriagewayOffset, 0)
	westOut := addNode("W_out", portStation("W_out", -mainlinePortal), -carriagewayOffset, 0)
	eastIn := addNode("E_in", portStation("E_in", mainlinePortal), -carriagewayOffset, 0)
	eastOut := addNode("E_out", portStation("E_out", mainlinePortal), carriagewayOffset, 0)
	southIn := addNode("S_in", carriagewayOffset, branchPortal, 0)
	southOut := addNode("S_out", -carriagewayOffset, branchPortal, 0)
	rightMainStation := params["right_main_station"]
	rightBranchStation := params["right_branch_station"]
	westSplit := addNode("W_split", -rightMainStation, carriagewayOffset, 0)
	eastMerge := addNode("E_merge", rightMainStation, carriagewayOffset, 0)
	loopSplit := addNode("Loop_split", -loopRadius-carriagewayOffset, -carriagewayOffset, 0)
	westMerge := addNode("W_merge", -mainlineStation, -carriagewayOffset, 0)
	southSplit := addNode("S_split", carriagewayOffset, rightBranchStation, 0)
	southMerge := addNode("S_merge", -carriagewayOffset, rightBranchStation, 0)
	northBridgeStart := addNode("North_bridge_start", carriagewayOffset, params["bridge_start"], 1)
	northBridgeEnd := addNode("North_bridge_end", carriagewayOffset, -loopRadius-carriagewayOffset, 1)
	southBridgeStart := addNode("South_bridge_start", -carriagewayOffset, -loopRadius-carriagewayOffset, 1)
	southBridgeEnd := addNode("South_bridge_end", -carriagewayOffset, params["bridge_start"], 1)

	// Curved ramps inherit the tangents of their connected carriageways.
	addWay := func(from, to string, lanes int, role string, curves []geometry.Curve) string {
		speed := 60 / 3.6
		if role == "mainline" {
			speed = params["speed_limit"]
		}
		if role == "right_ramp" && len(curves) > 0 {
			firstCurve := curves[0]
			lastCurve := curves[len(curves)-1]
			// Match the two receiving carriageways, including their independent bearings.
			var entryTangent, exitTangent maths.Vec3
			switch from {
			case westSplit:
				entryTangent, exitTangent = axis, branchAxis
			case southSplit:
				entryTangent, exitTangent = branchAxis.Mul(-1), axis
			}

			entryControlSpacing := firstCurve.Controls[1].Sub(firstCurve.Controls[0]).Length()
			exitControlSpacing := lastCurve.Controls[5].Sub(lastCurve.Controls[4]).Length()
			for i := 0; i < 3; i++ {
				firstCurve.Controls[i] = b.nodes[from].Position.Add(entryTangent.Mul(float64(i) * entryControlSpacing))
				lastCurve.Controls[5-i] = b.nodes[to].Position.Sub(exitTangent.Mul(float64(i) * exitControlSpacing))
			}
		}
		if len(curves) == 0 && (role == "mainline" || role == "branch") {
			start, end := b.nodes[from].Position, b.nodes[to].Position
			heading := axis
			if role == "branch" {
				heading = branchAxis
			}
			if end.Sub(start).Dot(heading) < 0 {
				heading = heading.Mul(-1)
			}
			first, last := heading, heading
			for _, port := range b.in.Ports {
				if port.ID == from {
					first = port.Forward
				}
				if port.ID == to {
					last = port.Forward
				}
			}
			// The two carriageways bend together up to the first merge station.
			// Keep the inner span straight through the C ramp junctions.
			if from == eastIn && rightMainStation > 0 {
				seam := toWorld(v(rightMainStation, -carriagewayOffset))
				approach, inner := seam.Sub(start).Length(), end.Sub(seam).Length()
				curves = []geometry.Curve{
					geometry.Quintic(start, seam, first.Mul(approach), heading.Mul(approach), maths.Vec3{}, maths.Vec3{}),
					geometry.Quintic(seam, end, heading.Mul(inner), heading.Mul(inner), maths.Vec3{}, maths.Vec3{}),
				}
				widenApproach(curves[0], axis, branchAxis.Mul(-1), carriagewayOffset)
			} else if from == westIn && mainlineStation > rightMainStation {
				seam := toWorld(v(-mainlineStation, carriagewayOffset))
				approach := seam.Sub(start).Length()
				inner := end.Sub(seam).Length()
				curves = []geometry.Curve{
					geometry.Quintic(start, seam, first.Mul(approach), axis.Mul(approach), maths.Vec3{}, maths.Vec3{}),
					geometry.Quintic(seam, end, axis.Mul(inner), axis.Mul(inner), maths.Vec3{}, maths.Vec3{}),
				}
				widenApproach(curves[0], axis, branchAxis, carriagewayOffset)
			} else {
				// Preserve a straight port throat for the pavement sampler's lane tangents.
				var lead, tail []geometry.Curve
				if from == southIn {
					next := start.Add(first.Mul(2))
					lead = []geometry.Curve{geometry.Quintic(start, next, first.Mul(2), first.Mul(2), maths.Vec3{}, maths.Vec3{})}
					start = next
				}
				if to == southOut {
					before := end.Sub(last.Mul(2))
					tail = []geometry.Curve{geometry.Quintic(before, end, last.Mul(2), last.Mul(2), maths.Vec3{}, maths.Vec3{})}
					end = before
				}
				length := end.Sub(start).Length()
				curves = []geometry.Curve{geometry.Quintic(start, end, first.Mul(length), last.Mul(length), maths.Vec3{}, maths.Vec3{})}
				switch {
				case from == southIn:
					widenApproach(curves[0], branchAxis, axis, carriagewayOffset)
				case to == southOut:
					widenApproach(curves[0], branchAxis, axis.Mul(-1), carriagewayOffset)
				case to == eastOut:
					widenApproach(curves[0], axis, branchAxis, carriagewayOffset)
				case to == westOut:
					widenApproach(curves[0], axis, branchAxis.Mul(-1), carriagewayOffset)
				}
				curves = append(append(lead, curves...), tail...)
			}
			if role == "mainline" {
				if from == eastIn || from == westIn {
					d := first.Mul(2)
					for i := 0; i < 3; i++ {
						curves[0].Controls[i] = curves[0].Controls[i].Add(d)
					}
					lead := geometry.Quintic(start, start.Add(d), d, d, maths.Vec3{}, maths.Vec3{})
					curves = append([]geometry.Curve{lead}, curves...)
				}
				if to == westOut || to == eastOut {
					d := last.Mul(2)
					tail := curves[len(curves)-1]
					for i := 3; i < 6; i++ {
						tail.Controls[i] = tail.Controls[i].Sub(d)
					}
					curves = append(curves, geometry.Quintic(end.Sub(d), end, d, d, maths.Vec3{}, maths.Vec3{}))
				}
			}
		}
		return b.profileWay(from, to, lanes, role, speed, curves)
	}

	// Two directed mainline carriageways.
	addWay(westIn, westSplit, lanes, "mainline", nil)
	addWay(westSplit, eastMerge, lanes, "mainline", nil)
	addWay(eastMerge, eastOut, lanes, "mainline", nil)
	addWay(eastIn, loopSplit, lanes, "mainline", nil)
	addWay(loopSplit, westMerge, lanes, "mainline", nil)
	addWay(westMerge, westOut, lanes, "mainline", nil)

	// Boundary ports can independently override branch lane counts.
	entryLanes := lanes
	exitLanes := lanes
	for _, port := range b.in.Ports {
		switch port.ID {
		case southIn:
			entryLanes = port.Lanes
		case southOut:
			exitLanes = port.Lanes
		}
	}
	addWay(southIn, southSplit, entryLanes, "branch", nil)
	addWay(southMerge, southOut, exitLanes, "branch", nil)

	// Direct right turns between the mainline and branch.
	addWay(westSplit, southMerge, 1, "right_ramp", spatialBend(
		v(-rightMainStation, carriagewayOffset),
		v(-params["right_control_x"], carriagewayOffset),
		v(-carriagewayOffset, params["right_control_y"]),
		v(-carriagewayOffset, rightBranchStation),
		0,
		0,
		westSouth,
	))
	addWay(southSplit, eastMerge, 1, "right_ramp", spatialBend(
		v(carriagewayOffset, rightBranchStation),
		v(carriagewayOffset, params["right_control_y"]),
		v(params["right_control_x"], carriagewayOffset),
		v(rightMainStation, carriagewayOffset),
		0,
		0,
		southEast,
	))
	addWay(southSplit, northBridgeStart, 1, "branch", nil)
	addWay(northBridgeStart, northBridgeEnd, 1, "branch", nil)
	// Turn beyond the loop envelope, then descend toward the receiving mainline.
	outerRadius := loopRadius + 2*carriagewayOffset
	loopCenter := v(-loopRadius-carriagewayOffset, -loopRadius-carriagewayOffset)
	outerApex := v(loopCenter.X, loopCenter.Y-outerRadius)
	firstCurve := circularArc(loopCenter, outerRadius, 0, -math.Pi/2, params["deck_height"], params["deck_height"], southWest)
	// Keep the end tangents horizontal while spreading the turn over the descent.
	mergePoint := v(-mainlineStation, -carriagewayOffset)
	controls := make([]maths.Vec3, 6)
	lateral := [...]float64{0, 0, .12, .88, 1, 1}
	for i := range controls {
		y := outerApex.Y + (mergePoint.Y-outerApex.Y)*lateral[i]
		z := params["deck_height"]
		if i >= 3 {
			z = 0
		}
		controls[i] = southWest(v(outerApex.X+(mergePoint.X-outerApex.X)*float64(i)/5, y))
		controls[i].Z = z
	}
	descentCurves := []geometry.Curve{{Controls: controls}}
	addWay(northBridgeEnd, westMerge, 1, "semi_direct_ramp", append(firstCurve, descentCurves...))

	// The loop climbs onto the southbound bridge before joining the branch.
	addWay(loopSplit, southBridgeStart, 1, "loop_ramp", circularArc(
		v(-loopRadius-carriagewayOffset, -loopRadius-carriagewayOffset),
		loopRadius,
		math.Pi/2,
		1.5*math.Pi,
		0,
		params["deck_height"],
		eastSouth,
	))
	addWay(southBridgeStart, southBridgeEnd, 1, "branch", nil)
	addWay(southBridgeEnd, southMerge, 1, "branch", nil)
	name := map[string]string{"N": "North", "S": "South", "W": "West", "E": "East"}[b.in.ID]
	if name == "" {
		name = b.in.ID
	}
	b.out.Interchange.Name = name + " trumpet"
}
