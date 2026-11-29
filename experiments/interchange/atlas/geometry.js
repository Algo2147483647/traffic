"use strict";

// The plan uses world coordinates. The elevation diagram uses its own labelled scale.
function drawGeometryInputs(svg, input, scale, mode, beginDrag) {
  const layer = el("g", { "data-input-layer": "" }, svg);
  const color = "#26745a";
  const center = input.center;
  const axis = input.direction;
  const length = Math.hypot(axis[0], axis[1]) || 1;
  const forward = [axis[0] / length, axis[1] / length];
  const normal = [-forward[1], forward[0]];
  const offset = (p, v, distance) => [
    p[0] + v[0] * distance,
    p[1] + v[1] * distance,
  ];
  function line(a, b, dash = "3 3") {
    el(
      "line",
      {
        x1: a[0],
        y1: a[1],
        x2: b[0],
        y2: b[1],
        stroke: color,
        "stroke-dasharray": dash,
        "vector-effect": "non-scaling-stroke",
        "pointer-events": "none",
      },
      layer,
    );
  }
  function handle(p, label, move) {
    const dot = el(
      "circle",
      {
        cx: p[0],
        cy: p[1],
        r: scale * 0.0055,
        fill: "white",
        stroke: color,
        "vector-effect": "non-scaling-stroke",
        cursor: "move",
      },
      layer,
    );
    el("title", {}, dot).textContent = label;
    dot.onpointerdown = (e) => {
      e.stopPropagation();
      beginDrag(e, move);
    };
    el(
      "text",
      {
        x: p[0] + scale * 0.009,
        y: p[1] - scale * 0.005,
        fill: color,
        "font-size": scale * 0.012,
        "pointer-events": "none",
      },
      layer,
    ).textContent = label;
  }
  function position(p, label) {
    handle(p, label, (at) => {
      p[0] = at.x;
      p[1] = at.y;
    });
  }
  function direction(p, v, label, up) {
    const tip = offset(p, v, scale * 0.065);
    line(p, tip, "");
    handle(tip, label, (at) => {
      const dx = at.x - p[0],
        dy = at.y - p[1],
        dist = Math.hypot(dx, dy);
      if (dist > 0) {
        if (up) {
          const turn = Math.atan2(dy, dx) - Math.atan2(v[1], v[0]);
          const [x, y] = up;
          up[0] = x * Math.cos(turn) - y * Math.sin(turn);
          up[1] = x * Math.sin(turn) + y * Math.cos(turn);
        }
        const xy = Math.sqrt(Math.max(0, 1 - v[2] * v[2]));
        v[0] = (dx / dist) * xy;
        v[1] = (dy / dist) * xy;
      }
    });
  }
  function dimension(p, v, obj, key, label) {
    if (!obj || !Object.hasOwn(obj, key)) return;
    const end = offset(p, v, obj[key]);
    line(p, end);
    handle(end, label + " " + fmt(obj[key]) + " m", (at) => {
      obj[key] = Math.max(0, (at.x - p[0]) * v[0] + (at.y - p[1]) * v[1]);
    });
  }
  if (mode === "frame") {
    position(center, "Center");
    direction(center, axis, "Main heading");
    const c = input.conditions;
    if (c) {
      const angle = c.rotation_radians || 0;
      const end = offset(
        center,
        [Math.cos(angle), Math.sin(angle)],
        scale * 0.11,
      );
      line(center, end);
      handle(end, "Rotation " + fmt((angle * 180) / Math.PI) + "°", (at) => {
        c.rotation_radians = Math.atan2(at.y - center[1], at.x - center[0]);
      });
    }
  }
  if (mode === "dimensions") {
    const c = input.conditions;
    dimension(center, forward, c, "approach_reach", "Mainline reach");
    dimension(center, normal, c, "branch_reach", "Branch reach");
    dimension(
      center,
      [-forward[0], -forward[1]],
      c,
      "right_turn_mainline_station",
      "Mainline turn station",
    );
    dimension(
      center,
      [-normal[0], -normal[1]],
      c,
      "right_turn_branch_station",
      "Branch turn station",
    );
    dimension(center, normal, c, "carriageway_offset", "Carriageway offset");
    dimension(center, forward, c, "lane_width", "Design lane width");
    const r = input.constraints.min_radius;
    if (r > 0) {
      el(
        "circle",
        {
          cx: center[0],
          cy: center[1],
          r,
          fill: "none",
          stroke: color,
          "stroke-dasharray": "3 3",
          "vector-effect": "non-scaling-stroke",
          "pointer-events": "none",
        },
        layer,
      );
      dimension(
        center,
        [-Math.SQRT1_2, -Math.SQRT1_2],
        input.constraints,
        "min_radius",
        "Minimum radius",
      );
    }
  }
  if (mode === "ports") {
    for (const p of input.ports || []) {
      direction(p.position, p.forward, "Heading", p.up);
      const horizontal = Math.hypot(p.forward[0], p.forward[1]) || 1;
      const n = [-p.forward[1] / horizontal, p.forward[0] / horizontal];
      dimension(p.position, n, p, "lane_width", "Lane width");
      const label = el(
        "text",
        {
          x: p.position[0],
          y: p.position[1] + scale * 0.021,
          fill: color,
          "font-size": scale * 0.012,
          "pointer-events": "none",
        },
        layer,
      );
      label.textContent = p.lanes + " lanes · z " + fmt(p.position[2]) + " m";
    }
    for (const [id, mouths] of Object.entries(input.terminals || {})) {
      for (const [side, mouth] of Object.entries(mouths)) {
        position(mouth.position, id + " " + side);
        direction(mouth.position, mouth.forward, side + " Heading", mouth.up);
      }
    }
  }
  if (mode === "elevation") {
    const c = input.constraints;
    const origin = [center[0] - scale * 0.22, center[1] + scale * 0.2];
    const gain = scale * 0.009;
    const diagramPoint = (run, rise) => [
      origin[0] + run * gain,
      origin[1] - rise * gain,
    ];
    line(diagramPoint(-4, 0), diagramPoint(55, 0), "");
    const clearance = c.min_clearance;
    const thickness = c.deck_thickness;
    for (const height of [clearance, clearance + thickness])
      line(diagramPoint(0, height), diagramPoint(19, height), "");
    handle(
      diagramPoint(0, clearance),
      "Clearance " + fmt(clearance) + " m",
      (at) => {
        c.min_clearance = Math.max(0, (origin[1] - at.y) / gain);
      },
    );
    handle(
      diagramPoint(19, clearance + thickness),
      "Deck thickness " + fmt(thickness) + " m",
      (at) => {
        c.deck_thickness = Math.max(
          0,
          (origin[1] - at.y) / gain - c.min_clearance,
        );
      },
    );
    const slopeEnd = diagramPoint(50, 25 * c.max_grade);
    line(diagramPoint(25, 0), slopeEnd, "");
    handle(slopeEnd, "Maximum grade " + fmt(100 * c.max_grade) + "%", (at) => {
      c.max_grade = Math.max(0, (origin[1] - at.y) / (25 * gain));
    });
  }
  if (mode === "boundary") {
    for (const way of input.boundary_ways || []) {
      for (const curve of way.reference_line || []) {
        curve.controls.forEach((p, i) => {
          if (i) line(curve.controls[i - 1], p);
          position(p, way.id + " P" + i);
        });
      }
    }
  }
}
