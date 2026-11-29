import { pointShapes } from "../generated/pointShapes";

type Shape = "xyz" | { readonly [key: string]: Shape };
class ScenePoint {
  constructor(
    public x: number,
    public y: number,
    public z: number,
  ) {}
  toJSON() {
    return [this.x, this.y, this.z];
  }
}

// Convert only fields declared as Vec3, including vectors inside keyed maps.
export function decodePoints(value: unknown, shape: Shape): unknown {
  if (shape === "xyz")
    return Array.isArray(value)
      ? new ScenePoint(value[0], value[1], value[2])
      : value;
  if (!value || typeof value !== "object") return value;
  const record = value as Record<string, unknown>;
  const element = shape["*"];
  if (element) {
    for (const key of Object.keys(record))
      record[key] = decodePoints(record[key], element);
  } else {
    for (const [key, child] of Object.entries(shape)) {
      if (key in record) record[key] = decodePoints(record[key], child);
    }
  }
  return value;
}

export function decodeFrame(value: unknown, kind: keyof typeof pointShapes) {
  return decodePoints(value, pointShapes[kind]);
}
