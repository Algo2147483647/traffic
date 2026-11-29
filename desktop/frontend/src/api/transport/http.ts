import { decodeFrame } from "./points";
export async function json<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, init);
  if (!response.ok) throw new Error(await response.text());
  const data = await response.json();
  return (path === "/api/control" ? decodeFrame(data, "snapshot") : data) as T;
}
