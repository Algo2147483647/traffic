import { journey } from "../../state/journey";
import type {Point} from "../../api/journey";
import { scene as state, select, emit } from "../../state/store";
import type { MapRenderer } from "../renderer/renderer";
export function bindMapGestures(
  canvas: HTMLCanvasElement,
  renderer: MapRenderer,
  setEndpoint: (which:"origin"|"destination",point:Point)=>unknown = ()=>{},
) {
  const { draw, screen, zoomAt, nodeVisible, levelVisible, personLevel } =
    renderer;
  const pointers = new Map<
    number,
    {
      x: number;
      y: number;
    }
  >();
  let moved = 0;
  const isMac = typeof navigator !== "undefined" && /Mac/.test(navigator.platform);
  let gestureScale: number | null = null;
  const cleanup: Array<() => void> = [];
  const on = (
    name: string,
    listener: (event: any) => void,
    options?: AddEventListenerOptions,
  ) => {
    canvas.addEventListener(name, listener, options);
    cleanup.push(() => canvas.removeEventListener(name, listener, options));
  };
  function canvasPoint(event: MouseEvent) {
    const rect = canvas.getBoundingClientRect();
    return { x: event.clientX - rect.left, y: event.clientY - rect.top };
  }
  on(
    "wheel",
    (event) => {
      event.preventDefault();
      if (gestureScale !== null) return;
      const p = canvasPoint(event);
      const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2
        ? canvas.getBoundingClientRect().height : 1;
      if (isMac && !event.ctrlKey && event.deltaMode === 0) {
        state.camera.panX -= event.deltaX * unit;
        state.camera.panY -= event.deltaY * unit;
        draw();
      } else {
        zoomAt(Math.exp(-event.deltaY * unit * (event.ctrlKey ? 0.01 : 0.0015)), p.x, p.y);
      }
    },
    { passive: false },
  );
  // Safari reports cumulative scales; Chromium reports ctrl-wheel.
  on("gesturestart", (event) => {
    event.preventDefault();
    gestureScale = event.scale > 0 ? event.scale : 1;
    moved = 5;
  }, { passive: false });
  on("gesturechange", (event) => {
    event.preventDefault();
    if (gestureScale === null || !(event.scale > 0)) return;
    const p = canvasPoint(event);
    zoomAt(event.scale / gestureScale, p.x, p.y);
    gestureScale = event.scale;
  }, { passive: false });
  on("gestureend", (event) => {
    event.preventDefault();
    gestureScale = null;
  }, { passive: false });
  on("pointerdown", (event) => {
    if (!pointers.size) moved = 0;
    else moved = 5;
    if (event.isTrusted) canvas.setPointerCapture(event.pointerId);
    pointers.set(event.pointerId, canvasPoint(event));
    canvas.classList.add("is-panning");
  });
  on("pointermove", (event) => {
    if (!pointers.has(event.pointerId)) return;
    const before = new Map(pointers),
      next = canvasPoint(event);
    pointers.set(event.pointerId, next);
    if (pointers.size === 1) {
      const old = before.get(event.pointerId);
      moved+=Math.hypot(next.x-old.x,next.y-old.y);
      state.camera.panX += next.x - old.x;
      state.camera.panY += next.y - old.y;
      draw();
    } else if (pointers.size === 2) {
      moved = 5;
      const oldPoints = [...before.values()],
        newPoints = [...pointers.values()];
      const oldDistance = Math.hypot(
          oldPoints[1].x - oldPoints[0].x,
          oldPoints[1].y - oldPoints[0].y,
        ),
        newDistance = Math.hypot(
          newPoints[1].x - newPoints[0].x,
          newPoints[1].y - newPoints[0].y,
        );
      const oldCenter = {
          x: (oldPoints[0].x + oldPoints[1].x) / 2,
          y: (oldPoints[0].y + oldPoints[1].y) / 2,
        },
        center = {
          x: (newPoints[0].x + newPoints[1].x) / 2,
          y: (newPoints[0].y + newPoints[1].y) / 2,
        };
      state.camera.panX += center.x - oldCenter.x;
      state.camera.panY += center.y - oldCenter.y;
      zoomAt(oldDistance ? newDistance / oldDistance : 1, center.x, center.y);
    }
  });
  function endPointer(event) {
    pointers.delete(event.pointerId);
    if (!pointers.size) canvas.classList.remove("is-panning");
  }
  on("pointerup", endPointer);
  on("pointercancel", endPointer);
  on("lostpointercapture", endPointer);
  on("click", (event) => {
    if (!state.snapshot || !state.transform) return;
    if(moved>4){moved=0;return;}
    const click = canvasPoint(event);
    if(state.mapView === "preview" && journey.picking) {
      const t=state.transform, scale=t.baseScale*state.camera.zoom;
      void setEndpoint(journey.picking,{x:(click.x-t.baseOx-state.camera.panX)/scale,y:(click.y-t.baseOy-state.camera.panY)/scale/Math.cos(state.cameraPitch||0),z:0});draw();return;
    }
    if (state.showRadio && state.mapView !== "traffic" && state.mapView !== "preview") {
      const site = state.city.communications?.sites.find(
        (s) =>
          levelVisible(s.position_m.z + s.mast_height_m) &&
          Math.hypot(
            screen(s.position_m).x - click.x,
            screen(s.position_m).y - click.y,
          ) <
            Math.max(
              4,
              Math.min(10, state.transform.baseScale * state.camera.zoom * 22),
            ),
      );
      if (site) {
        select({ type: "radio-site", id: site.id });
        draw();
        return;
      }
    }
    if (state.mapView === "communications") return;
    const metro = state.snapshot.metro;
    const exchange = (metro?.interchanges || [])
      .filter((x) =>
        x.stations.some((id) =>
          levelVisible(metro.stations.find((s) => s.id === id)?.position.z),
        ),
      )
      .map((x) => ({
        site: x,
        d: Math.hypot(
          screen(x.position).x - click.x,
          screen(x.position).y - click.y,
        ),
      }))
      .filter((x) => x.d < 14)
      .sort((a, b) => a.d - b.d)[0]?.site;
    if (exchange) {
      select({ type: "metro-station", id: exchange.id });
      draw();
      return;
    }
    const t = state.snapshot.taxi;
    if (state.mapView !== "preview" && t && levelVisible(0)) {
      const stop = t.stops.find((st) => {
        const p = screen(st.position);
        return Math.hypot(p.x - click.x, p.y - click.y) < 10;
      });
      if (stop) {
        const o = t.orders.find(
          (o) =>
            o.pickup === stop.id &&
            ["Waiting", "Assigned", "Boarding"].includes(o.state),
        );
        if (o) {
          select({ type: "order", id: o.id });
          draw();
          return;
        }
      }
    }
    let intersectionMatch = null,
      intersectionDistance = 18;
    state.city.intersections
      .filter(nodeVisible)
      .sort((a, b) => (a.position.z || 0) - (b.position.z || 0))
      .forEach((item) => {
        const p = screen({...item.position,z:item.position.z}),
          d = Math.hypot(p.x - click.x, p.y - click.y);
        if (d < intersectionDistance) {
          intersectionMatch = item;
          intersectionDistance = d;
        }
      });
    const group = (state.city.interchanges || [])
      .filter((g) =>
        state.city.intersections.some(
          (n) => n.interchange === g.id && nodeVisible(n),
        ),
      )
      .find(
        (g) =>
          intersectionMatch?.interchange === g.id ||
          Math.hypot(
            screen(g.center).x - click.x,
            screen(g.center).y - click.y,
          ) < 45,
      );
    let selection = state.selected;
    if (group) selection = { type: "interchange", id: group.id };
    else if (intersectionMatch)
      selection = { type: "intersection", id: intersectionMatch.id };
    else {
      let personMatch = null,
        distance = 13;
      state.snapshot.people
        .filter((p) => state.mapView !== "preview" && levelVisible(personLevel(p)))
        .forEach((person) => {
          const p = screen({...person.position,z:person.position.z}),
            d = Math.hypot(p.x - click.x, p.y - click.y);
          if (d < distance) {
            personMatch = person;
            distance = d;
          }
        });
      if (personMatch) selection = { type: "person", id: personMatch.id };
    }
    select(selection);
    draw();
  });

  return () => {
    cleanup.forEach((f) => f());
    pointers.clear();
  };
}
