"use strict";

const $ = (id) => document.getElementById(id),
  ns = "http://www.w3.org/2000/svg",
  colors = { arc: "#a34808", bezier: "#245789", line: "#505961" };
const esc = (x) =>
  String(x ?? "").replace(
    /[&<>"]/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c],
  );
const fmt = (x) => (typeof x === "number" ? Number(x.toFixed(3)) : x);
let current,
  box,
  initial,
  drag,
  portDrag,
  timer,
  revision = 0,
  preserveView = false;
const originals = structuredClone(FACILITIES),
  drafts = new Map();
const hosted =
  location.protocol === "http:" &&
  location.hostname === "127.0.0.1" &&
  location.port === "8767";
function draft() {
  if (!drafts.has(current.ID))
    drafts.set(current.ID, structuredClone(current.Input));
  return drafts.get(current.ID);
}
function ports() {
  return draft().ports || [];
}
const inputTable = ProtocolTable.create(
  $("inputs"),
  ATLAS_SCHEMA.input,
  editField,
);
const outputTable = ProtocolTable.create($("outputs"), ATLAS_SCHEMA.output);
let geometryDrag,
  geometryScale = 1;
function translateMouths(port, old) {
  const mouths = draft().terminals?.[port.id];
  if (!mouths || !old) return;
  for (const mouth of Object.values(mouths)) {
    for (const axis of [0, 1, 2])
      mouth.position[axis] += port.position[axis] - old[axis];
  }
}
function editField(path, value) {
  const before =
    path[0] === "ports"
      ? new Map(ports().map((p) => [p.id, { ...p.position }]))
      : null;
  const parent = path.slice(0, -1).reduce((obj, key) => obj[key], draft());
  const key = path.at(-1);
  if (value === undefined) delete parent[key];
  else parent[key] = value;
  if (before) for (const p of ports()) translateMouths(p, before.get(p.id));
  preserveView = true;
  render();
  schedule();
}
function drawHandles() {
  const svg = $("map");
  svg.querySelector("[data-input-layer]")?.remove();
  drawGeometryInputs(
    svg,
    draft(),
    geometryScale,
    $("geometry-mode").value,
    (event, move) => {
      geometryDrag = { pointer: event.pointerId, move };
      svg.setPointerCapture(event.pointerId);
    },
  );
}
$("geometry-mode").onchange = drawHandles;
function point(event) {
  let p = $("map").createSVGPoint();
  p.x = event.clientX;
  p.y = event.clientY;
  return p.matrixTransform($("map").getScreenCTM().inverse());
}
function selectPort(index) {
  let p = ports()[index];
  $("port-info").dataset.selected = p.id;
  $("port-info").innerHTML =
    "<p><b>" +
    esc(p.id) +
    "</b></p><p>X: " +
    fmt(p.position[0]) +
    " m · Y: " +
    fmt(p.position[1]) +
    ' m</p><label>Elevation Z / m <input id="port-z" type="number" step="0.5" value="' +
    esc(p.position[2]) +
    '"></label><label>Lane count <input id="port-lanes" type="number" min="1" step="1"></label><label>Lane width / m <input id="port-width" type="number" min="0" step="0.1"></label>';
  for (const [id, key] of [
    ["port-lanes", "lanes"],
    ["port-width", "lane_width"],
  ]) {
    const control = $(id);
    control.value = p[key];
    control.onchange = () => {
      if (control.reportValidity() && Number.isFinite(control.valueAsNumber))
        editField(["ports", index, key], control.valueAsNumber);
    };
  }
  $("port-z").onchange = (e) => {
    let z = Number(e.target.value);
    if (Number.isFinite(z)) {
      const old = { ...p.position };
      p.position[2] = z;
      translateMouths(p, old);
      schedule();
    }
  };
}
let pending,
  submitted = -1;
function schedule() {
  inputTable.draw(draft());
  revision++;
  pending?.abort();
  clearTimeout(timer);
  $("status").textContent = "Changes pending…";
  timer = setTimeout(regenerate, 200);
}
async function regenerate() {
  if (submitted === revision) return;
  submitted = revision;
  if (!hosted) {
    $("status").textContent = "Start the local editor to regenerate.";
    return;
  }
  let id = current.ID,
    version = revision,
    payload = structuredClone(draft());
  $("status").textContent = "Generating network…";
  try {
    pending = new AbortController();
    let response = await fetch("/preview", {
      signal: pending.signal,
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    if (!response.ok) throw new Error(await response.text());
    let result = await response.json();
    if (version !== revision || current.ID !== id) return;
    const index = +$("facility").value;
    FACILITIES[index] = { ...result, ID: id, Source: originals[index].Source };
    preserveView = true;
    render(true);
    $("status").textContent = "Network updated";
  } catch (error) {
    if (version === revision && current.ID === id)
      $("status").textContent =
        "Generation failed · Showing the previous network. " + error.message;
  }
}

function arcRadius(s) {
  let [a, b, c] = [
    s.Points[0],
    s.Points[Math.floor(s.Points.length / 2)],
    s.Points.at(-1),
  ];
  let d = 2 * (a[0] * (b[1] - c[1]) + b[0] * (c[1] - a[1]) + c[0] * (a[1] - b[1]));
  if (Math.abs(d) < 1e-10) return "—";
  let q = (p) => p[0] * p[0] + p[1] * p[1];
  let x = (q(a) * (b[1] - c[1]) + q(b) * (c[1] - a[1]) + q(c) * (a[1] - b[1])) / d;
  let y = (q(a) * (c[0] - b[0]) + q(b) * (a[0] - c[0]) + q(c) * (b[0] - a[0])) / d;
  let r = Math.hypot(a[0] - x, a[1] - y),
    error = Math.max(
      ...s.Points.map((p) => Math.abs(Math.hypot(p[0] - x, p[1] - y) - r)),
    );
  return error < 1e-5 ? fmt(r) + " m" : "Elliptical arc";
}
function el(name, attrs, parent) {
  let n = document.createElementNS(ns, name);
  for (let k in attrs) n.setAttribute(k, attrs[k]);
  parent.append(n);
  return n;
}
function show(w, index) {
  let s = w.Segments[index],
    points = s.Points,
    len = 0;
  for (let i = 1; i < points.length; i++)
    len += Math.hypot(
      points[i][0] - points[i - 1][0],
      points[i][1] - points[i - 1][1],
      points[i][2] - points[i - 1][2],
    );
  $("detail").innerHTML =
    "<b>" +
    esc(w.ID) +
    "</b><p>" +
    esc(w.From) +
    " → " +
    esc(w.To) +
    "</p><table><thead><tr><th>Segment</th><th>Type</th><th>Arc radius</th><th>Length m</th><th>Start XYZ m</th><th>End XYZ m</th></tr></thead><tbody>" +
    w.Segments.map(
      (a, i) =>
        '<tr style="color:' +
        colors[a.Kind] +
        '"><td>' +
        (i + 1) +
        (i === index ? " · selected" : "") +
        "</td><td>" +
        a.Kind +
        "</td><td>" +
        (a.Kind === "arc" ? arcRadius(a) : "—") +
        "</td><td>" +
        (i === index ? fmt(len) : "") +
        "</td><td>" +
        Object.values(a.Points[0]).map(fmt).join(", ") +
        "</td><td>" +
        Object.values(a.Points.at(-1)).map(fmt).join(", ") +
        "</td></tr>",
    ).join("") +
    "</tbody></table>";
}
function apply() {
  $("map").setAttribute("viewBox", box.join(" "));
}
// Keep circles round and the same world point centered when the sidebar moves.
let mapHeight = $("map").getBoundingClientRect().height;
new ResizeObserver(([entry]) => {
  const { width, height } = entry.contentRect;
  if (!box || !width || !height || !mapHeight) return;
  const units = box[3] / mapHeight;
  const nextWidth = width * units,
    nextHeight = height * units;
  box = [
    box[0] + (box[2] - nextWidth) / 2,
    box[1] + (box[3] - nextHeight) / 2,
    nextWidth,
    nextHeight,
  ];
  mapHeight = height;
  apply();
}).observe($("map"));
function render(keepInputs = false) {
  current = FACILITIES[+$("facility").value];

  let svg = $("map");
  svg.replaceChildren();
  let pts = current.Ways.flatMap((w) => w.Segments.flatMap((s) => s.Points));
  let xs = pts.map((p) => p[0]),
    ys = pts.map((p) => p[1]),
    minX = Math.min(...xs),
    minY = Math.min(...ys),
    width = Math.max(...xs) - minX,
    height = Math.max(...ys) - minY,
    pad = Math.max(width, height) * 0.08;
  let rect = svg.getBoundingClientRect(),
    aspect = Math.max(1, rect.width) / Math.max(1, rect.height);
  let vw = width + pad * 2,
    vh = height + pad * 2;
  if (vw / vh < aspect) vw = vh * aspect;
  else vh = vw / aspect;
  initial = [minX + width / 2 - vw / 2, minY + height / 2 - vh / 2, vw, vh];
  if (!preserveView) box = [...initial];
  preserveView = false;
  apply();
  let count = 0;
  $("ways").replaceChildren();
  for (let w of current.Ways) {
    w.Segments.forEach((s, i) => {
      let d = s.Points.map((p, j) => (j ? "L" : "M") + p[0] + "," + p[1]).join(
        " ",
      );
      let path = el(
        "path",
        {
          d,
          fill: "none",
          stroke: colors[s.Kind],
          "stroke-width": s.Kind === "arc" ? 3.5 : 1.6,
        },
        svg,
      );
      path.onclick = () => show(w, i);
      let title = el("title", {}, path);
      title.textContent = w.ID + " · " + (i + 1) + " · " + s.Kind;
      for (let p of [s.Points[0], s.Points.at(-1)])
        el(
          "circle",
          {
            cx: p[0],
            cy: p[1],
            r: Math.max(width, height) * 0.002,
            fill: colors[s.Kind],
          },
          svg,
        );
      if (s.Kind === "arc") count++;
    });
    if ($("labels").checked) {
      let p = w.Segments[0]?.Points[0];
      if (p) {
        let t = el(
          "text",
          {
            x: p[0],
            y: p[1],
            fill: "#38434b",
            "font-size": Math.max(width, height) * 0.011,
          },
          svg,
        );
        t.textContent = w.ID.replace(current.ID + "_", "");
      }
    }
    if (w.Segments.some((s) => s.Kind === "arc")) {
      let b = document.createElement("button");
      b.textContent = w.ID;
      b.onclick = () =>
        show(
          w,
          w.Segments.findIndex((s) => s.Kind === "arc"),
        );
      $("ways").append(b);
    }
  }
  for (let [index, p] of ports().entries()) {
    let marker = el(
      "circle",
      {
        cx: p.position[0],
        cy: p.position[1],
        r: Math.max(width, height) * 0.008,
        fill: "#7950a5",
        stroke: "#fff",
        "stroke-width": 1.5,
        "vector-effect": "non-scaling-stroke",
        cursor: "move",
        "data-port": p.id,
      },
      svg,
    );
    let title = el("title", {}, marker);
    let role =
      draft().type === "trumpet"
        ? { W: "A", E: "B", S: "C" }[p.id.split("_").at(-2)] || ""
        : "";
    if (role) {
      let t = el(
        "text",
        {
          "data-role-for": p.id,
          x: p.position[0],
          y: p.position[1] - 8,
          fill: "#593686",
          "text-anchor": "middle",
          "pointer-events": "none",
          "font-size": Math.max(width, height) * 0.014,
        },
        svg,
      );
      t.textContent = role;
    }
    title.textContent = role + " PORT " + p.id + " · Drag to move";
    marker.onpointerdown = (e) => {
      e.stopPropagation();
      selectPort(index);
      if (!hosted) {
        $("status").textContent = "Open the local editor to move ports.";
        return;
      }
      let paired = draft().type === "trumpet" && !e.shiftKey;
      let arm = p.id.replace(/_(in|out)$/, "");
      let members = ports()
        .filter(
          (q) => q === p || (paired && q.id.replace(/_(in|out)$/, "") === arm),
        )
        .map((q) => ({ port: q, x: q.position[0], y: q.position[1] }));
      portDrag = {
        index,
        pointer: e.pointerId,
        start: point(e),
        members,
        moved: false,
      };
      svg.setPointerCapture(e.pointerId);
    };
  }
  if (!count) $("ways").textContent = "No circular arcs.";
  $("summary").innerHTML =
    "<h2>" +
    esc(current.ID) +
    " · " +
    esc(current.Parameters.type) +
    "</h2><p>" +
    current.Ways.length +
    ' internal ways · <span class="badge">' +
    count +
    " arc segments</span></p>";
  let layout = current.Parameters.layout || {},
    params = { ...layout, ...(current.Source.geometry_params || {}) };
  $("params").innerHTML =
    "<table><thead><tr><th>Parameter</th><th>Value</th></tr></thead><tbody>" +
    Object.entries(params)
      .map(
        ([k, v]) =>
          "<tr><td>" +
          esc(k) +
          "</td><td>" +
          esc(typeof v === "object" ? JSON.stringify(v) : fmt(v)) +
          "</td></tr>",
      )
      .join("") +
    "</tbody></table>";
  geometryScale = Math.max(width, height);
  drawHandles();
  if (keepInputs !== true) inputTable.draw(draft());
  outputTable.draw(current.Result);
  const selected = ports().findIndex(
    (port) => port.id === $("port-info").dataset.selected,
  );
  if (selected >= 0) selectPort(selected);
  else $("port-info").replaceChildren();
  $("detail").textContent = "";
}
FACILITIES.forEach((f, i) => {
  let o = document.createElement("option");
  o.value = i;
  o.textContent = f.ID + " · " + f.Parameters.type;
  $("facility").append(o);
});
$("facility").value = Math.max(
  0,
  FACILITIES.findIndex((f) => f.ID === (location.hash.slice(1) || "DW6000")),
);
$("facility").onchange = () => {
  revision++;
  clearTimeout(timer);
  portDrag = null;
  geometryDrag = null;
  render();
  location.hash = current.ID;
  $("port-info").replaceChildren();
  if (hosted && JSON.stringify(draft()) !== JSON.stringify(current.Input))
    schedule();
  else $("status").textContent = "Ready";
};
$("labels").onchange = render;
$("fit").onclick = () => {
  const bounds = $("map").getBBox();
  const screen = $("map").getBoundingClientRect();
  const units =
    Math.max(bounds.width / screen.width, bounds.height / screen.height) * 1.1;
  const width = units * screen.width,
    height = units * screen.height;
  box = [
    bounds.x + (bounds.width - width) / 2,
    bounds.y + (bounds.height - height) / 2,
    width,
    height,
  ];
  apply();
};
$("map").addEventListener(
  "wheel",
  (e) => {
    e.preventDefault();
    let r = $("map").getBoundingClientRect(),
      factor = Math.exp(e.deltaY * 0.001),
      x = (e.clientX - r.left) / r.width,
      y = (e.clientY - r.top) / r.height;
    box = [
      box[0] + box[2] * x * (1 - factor),
      box[1] + box[3] * y * (1 - factor),
      box[2] * factor,
      box[3] * factor,
    ];
    apply();
  },
  { passive: false },
);
$("map").onpointerdown = (e) => {
  drag = [e.clientX, e.clientY, ...box];
  $("map").setPointerCapture(e.pointerId);
};
$("map").onpointermove = (e) => {
  if (geometryDrag?.pointer === e.pointerId) {
    geometryDrag.move(point(e));
    drawHandles();
    schedule();
    return;
  }
  if (portDrag) {
    if (e.pointerId !== portDrag.pointer) return;
    const at = point(e),
      dx = at.x - portDrag.start.x,
      dy = at.y - portDrag.start.y;
    for (const m of portDrag.members) {
      const pos = m.port.position;
      const old = { ...pos };
      pos[0] = m.x + dx;
      pos[1] = m.y + dy;
      translateMouths(m.port, old);
      const id = CSS.escape(m.port.id);
      const dot = $("map").querySelector('[data-port="' + id + '"]');
      dot.setAttribute("cx", pos[0]);
      dot.setAttribute("cy", pos[1]);
      const role = $("map").querySelector('[data-role-for="' + id + '"]');
      if (role) {
        role.setAttribute("x", pos[0]);
        role.setAttribute("y", pos[1] - 8);
      }
    }
    drawHandles();
    portDrag.moved = true;
    selectPort(portDrag.index);
    schedule();
    return;
  }
  if (!drag) return;
  let r = $("map").getBoundingClientRect();
  box = [
    drag[2] - ((e.clientX - drag[0]) * drag[4]) / r.width,
    drag[3] - ((e.clientY - drag[1]) * drag[5]) / r.height,
    drag[4],
    drag[5],
  ];
  apply();
};
function finishDrag(e) {
  if (geometryDrag?.pointer === e.pointerId) {
    geometryDrag = null;
    clearTimeout(timer);
    regenerate();
  }
  if (portDrag?.pointer === e.pointerId) {
    const moved = portDrag.moved;
    portDrag = null;
    if (moved) {
      clearTimeout(timer);
      regenerate();
    }
  }
  drag = null;
}
$("map").onpointerup = finishDrag;
$("map").onpointercancel = finishDrag;
render();
$("service").innerHTML = hosted
  ? ""
  : '<p>Static preview. <a style="color:#7950a5" href="http://127.0.0.1:8767/">Open local editor</a>. If unavailable, run start-editor.cmd.</p>';
if (location.protocol === "file:") {
  const editor = new URL("http://127.0.0.1:8767/");
  $("status").textContent = "Connecting…";
  fetch(editor, {
    mode: "no-cors",
    cache: "no-store",
    signal: AbortSignal.timeout(2000),
  })
    .then(() => {
      editor.hash = current.ID;
      location.replace(editor.href);
    })
    .catch(() => {
      $("status").textContent =
        "Static preview. Run start-editor.cmd to enable editing.";
    });
}
$("reset-ports").onclick = () => {
  revision++;
  clearTimeout(timer);
  let i = +$("facility").value;
  FACILITIES[i] = structuredClone(originals[i]);
  drafts.delete(current.ID);
  render();
  $("port-info").replaceChildren();
  $("status").textContent = "Original inputs and network restored";
};
$("export-ports").onclick = () => {
  let blob = new Blob(
      [JSON.stringify({ id: current.ID, ports: ports() }, null, 2)],
      { type: "application/json" },
    ),
    url = URL.createObjectURL(blob),
    a = document.createElement("a");
  a.href = url;
  a.download = current.ID + "-ports.json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
};
