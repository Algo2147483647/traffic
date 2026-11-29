import { decodePoints } from "./transport/points";
import { json } from "./transport/http";
export type Point = { x: number; y: number; z?: number };
export type Trip = {
  seconds: number;
  algorithm: string;
  assumptions: string[];
  legs: { mode: string; label: string; seconds: number; points: Point[] }[];
};
export function requestJourney(
  origin: Point,
  destination: Point,
  signal: AbortSignal,
) {
  const xyz = (p: Point) => [p.x, p.y, p.z ?? 0];
  return json<Trip>("/api/traffic/route", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      origin: xyz(origin),
      destination: xyz(destination),
    }),
    signal,
  }).then(
    (trip) =>
      decodePoints(trip, { legs: { "*": { points: { "*": "xyz" } } } }) as Trip,
  );
}
