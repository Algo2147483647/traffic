// A stable identity per line, shared by tracks, trains and station details.
export function metroStyle(id: number, preview = false) {
  const hue = (id * 137.507764 + 200) % 360;
  return { color: `hsl(${hue.toFixed(2)} ${preview ? 75 : 32}% ${(preview ? 64 : 43) + (Math.floor(id / 11) % 3) * 4}%)`,
    dash: [[], [14, 5], [3, 4]][Math.floor(id / 11) % 3],
    pattern: ["Solid", "Dashed", "Dotted"][Math.floor(id / 11) % 3] };
}
