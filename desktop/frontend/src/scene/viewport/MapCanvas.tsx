import {createFrameScheduler} from '../renderer/scheduler';
import { useEffect, useRef } from "react";
import { scene, emit, subscribe } from "../../state/store";
import { createRenderer } from "../renderer/renderer";
import { mapController } from "../camera/controller";
import { bindMapGestures } from "../interaction/mapGestures";
export function MapCanvas({onEndpoint}:{onEndpoint:(which:"origin"|"destination",point:{x:number;y:number;z?:number})=>unknown}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const renderer = createRenderer(canvas.current, scene, emit, () => {
      const panel = document.querySelector(".right-stack");
      return {
        stats: document.querySelector(".stats-overlay").getBoundingClientRect(),
        details: panel.getBoundingClientRect(),
        detailsOpen: !panel.classList.contains("collapsed"),
      };
    });
    mapController.current = renderer;
    const gestures = bindMapGestures(canvas.current, renderer,onEndpoint);
    let city = scene.city,
      geometry = "";
    const scheduler = createFrameScheduler(() => {
        if (city !== scene.city) {
          city = scene.city;
          renderer.updateCity();
        } else {
          const next = JSON.stringify(
            scene.snapshot?.metro?.lines.map((l) => [
              l.id,
              l.track,
              l.reverse_track,
            ]),
          );
          if (next !== geometry) {
            geometry = next;
            renderer.fitCanvas();
          } else renderer.draw();
        }
    });
    const stop = subscribe(()=>scheduler.invalidate());
    const observer = new ResizeObserver(() => renderer.fitCanvas());
    observer.observe(canvas.current);
    if (city) renderer.updateCity();
    return () => {
      stop();
      gestures();
      renderer.dispose();
      observer.disconnect();
      scheduler.dispose();
      mapController.current = null;
    };
  }, []);
  return (
    <canvas
      ref={canvas}
      id="city-canvas"
      tabIndex={0}
      aria-label="Interactive lane-level map of Meridian City traffic"
    />
  );
}
