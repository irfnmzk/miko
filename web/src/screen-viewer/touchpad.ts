export interface Point {
  x: number;
  y: number;
}

export interface Bounds {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

export type Tap = "left" | "right" | null;

export const touchpadSpeed = 1.6;
export const holdToDragMs = 450;
const tapTravel = 10;
const tapMs = 260;

function clamp(value: number, low: number, high: number): number {
  return Math.min(Math.max(value, low), high);
}

export function movedPointer(pointer: Point, delta: Point, bounds: Bounds): Point {
  return {
    x: clamp(pointer.x + delta.x * touchpadSpeed, bounds.left, bounds.right - 1),
    y: clamp(pointer.y + delta.y * touchpadSpeed, bounds.top, bounds.bottom - 1),
  };
}

export function tapOf(gesture: { fingers: number; travel: number; durationMs: number }): Tap {
  if (gesture.travel > tapTravel || gesture.durationMs > tapMs) return null;
  if (gesture.fingers === 1) return "left";
  if (gesture.fingers === 2) return "right";
  return null;
}

export function travelled(start: Point, end: Point): number {
  return Math.hypot(end.x - start.x, end.y - start.y);
}
