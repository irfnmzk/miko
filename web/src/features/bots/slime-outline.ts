import { type SlimeShape, type SlimeSpec, slimeSpecs } from "~/features/bots/slime-shapes";

interface Point {
  x: number;
  y: number;
}

export interface SlimeFace {
  eyesY: number;
  mouthY: number;
  spread: number;
  topY: number;
}

const pointCount = 24;
const frameCount = 5;
const centerX = 50;
const floorY = 87;
const wobble = 0.3;
const top = -Math.PI / 2;

function closeness(angle: number, center: number, width: number): number {
  const distance = Math.atan2(Math.sin(angle - center), Math.cos(angle - center));
  return Math.exp(-((distance / width) ** 2));
}

function centerY(spec: SlimeSpec): number {
  return floorY - spec.height * 0.82;
}

function reach(spec: SlimeSpec, angle: number): number {
  let length = 1;
  for (const bump of spec.bumps) length += bump.height * closeness(angle, bump.angle, bump.width);
  if (spec.pinch > 0) {
    length -= spec.pinch * (closeness(angle, 0, 0.45) + closeness(angle, Math.PI, 0.45));
  }
  return length;
}

function restingPoint(spec: SlimeSpec, angle: number): Point {
  const length = reach(spec, angle);
  let x = centerX + spec.width * length * Math.cos(angle);
  let y = centerY(spec) + spec.height * length * Math.sin(angle);
  if (spec.swirl && Math.sin(angle) < -0.7) x += (7 * (-Math.sin(angle) - 0.7)) / 0.3;
  if (spec.wavyHem && Math.sin(angle) > 0.3) return { x, y: floorY - 3 + 4 * Math.sin(7 * angle) };
  return { x, y: Math.min(y, floorY) };
}

function wobbled(point: Point, angle: number, index: number, phase: number): Point {
  const turn = phase * 2 * Math.PI;
  let amount =
    wobble * Math.sin(turn + index * 0.9) + (wobble / 3) * Math.sin(2 * turn + index * 0.5);
  if (Math.sin(angle) > 0.5) amount *= 0.25;
  return {
    x: point.x + amount * Math.cos(angle),
    y: point.y + amount * Math.sin(angle) * 0.8,
  };
}

function outline(spec: SlimeSpec, phase: number): Point[] {
  return Array.from({ length: pointCount }, (_, index) => {
    const angle = top + (2 * Math.PI * index) / pointCount;
    return wobbled(restingPoint(spec, angle), angle, index, phase);
  });
}

function rounded(value: number): string {
  return value.toFixed(1);
}

function smoothPath(points: Point[]): string {
  const at = (index: number): Point =>
    points[(index + points.length) % points.length] ?? { x: centerX, y: floorY };
  const segments = points.map((current, index) => {
    const before = at(index - 1);
    const next = at(index + 1);
    const after = at(index + 2);
    const first = {
      x: current.x + (next.x - before.x) / 6,
      y: current.y + (next.y - before.y) / 6,
    };
    const second = { x: next.x - (after.x - current.x) / 6, y: next.y - (after.y - current.y) / 6 };
    return `C${rounded(first.x)} ${rounded(first.y)} ${rounded(second.x)} ${rounded(second.y)} ${rounded(next.x)} ${rounded(next.y)}`;
  });
  const start = at(0);
  return `M${rounded(start.x)} ${rounded(start.y)} ${segments.join(" ")}Z`;
}

const framesByShape = new Map<SlimeShape, string[]>();

export function slimeFrames(shape: SlimeShape): string[] {
  const known = framesByShape.get(shape);
  if (known !== undefined) return known;
  const spec = slimeSpecs[shape];
  const frames = Array.from({ length: frameCount }, (_, index) =>
    smoothPath(outline(spec, index / frameCount)),
  );
  framesByShape.set(shape, frames);
  return frames;
}

export function slimeFace(shape: SlimeShape): SlimeFace {
  const spec = slimeSpecs[shape];
  const middle = centerY(spec);
  return {
    eyesY: middle - 3 - spec.faceLift,
    mouthY: middle + 9 - spec.faceLift,
    spread: Math.min(12, spec.width * 0.36),
    topY: middle - spec.height,
  };
}
