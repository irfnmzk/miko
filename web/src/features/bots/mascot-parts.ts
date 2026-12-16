import type { BotPicture } from "~/api/types";

export const mascotShapes = [
  "circle",
  "squircle",
  "hex",
  "drop",
  "triangle",
  "diamond",
  "pill",
  "tall",
  "flower",
  "shield",
  "octagon",
] as const;

export const mascotEyes = [
  "dot",
  "happy",
  "wink",
  "line",
  "big",
  "sleepy",
  "oval",
  "spark",
  "specs",
] as const;

export const mascotMouths = ["smile", "open", "flat", "o", "grin", "cat", "none"] as const;

export const mascotColorNames = [
  "blue",
  "sky",
  "teal",
  "green",
  "lime",
  "amber",
  "orange",
  "red",
  "pink",
  "violet",
  "indigo",
  "slate",
] as const;

export type MascotShape = (typeof mascotShapes)[number];
export type MascotEyes = (typeof mascotEyes)[number];
export type MascotMouth = (typeof mascotMouths)[number];
export type MascotColor = (typeof mascotColorNames)[number];

export const mascotColors: Readonly<Record<MascotColor, string>> = {
  blue: "#5aa8ff",
  sky: "#38bdf8",
  teal: "#2dd4bf",
  green: "#34d399",
  lime: "#a3e635",
  amber: "#fbbf24",
  orange: "#fb923c",
  red: "#f87171",
  pink: "#f472b6",
  violet: "#a78bfa",
  indigo: "#818cf8",
  slate: "#cbd5e1",
};

export const mascotTileColors: Readonly<Record<MascotColor, string>> = {
  blue: "#2d4fd8",
  sky: "#0a7fc0",
  teal: "#0c8f84",
  green: "#15954a",
  lime: "#4f8a0c",
  amber: "#c97f05",
  orange: "#e2600c",
  red: "#d42a2a",
  pink: "#cf2774",
  violet: "#7534e6",
  indigo: "#4b43dc",
  slate: "#4b5563",
};

export interface Mascot {
  shape: MascotShape;
  eyes: MascotEyes;
  mouth: MascotMouth;
  color: MascotColor;
}

function oneOf<T extends string>(choices: readonly T[], value: string, fallback: T): T {
  return choices.find((choice) => choice === value) ?? fallback;
}

function pick<T>(choices: readonly T[], random: () => number, fallback: T): T {
  const index = Math.min(choices.length - 1, Math.floor(random() * choices.length));
  return choices[index] ?? fallback;
}

export function toMascot(picture: BotPicture): Mascot {
  return {
    shape: oneOf(mascotShapes, picture.shape, "squircle"),
    eyes: oneOf(mascotEyes, picture.eyes, "dot"),
    mouth: oneOf(mascotMouths, picture.mouth, "smile"),
    color: oneOf(mascotColorNames, picture.color, "blue"),
  };
}

export function randomMascot(random: () => number = Math.random): Mascot {
  return {
    shape: pick(mascotShapes, random, "squircle"),
    eyes: pick(mascotEyes, random, "dot"),
    mouth: pick(mascotMouths, random, "smile"),
    color: pick(mascotColorNames, random, "blue"),
  };
}

const labels: Readonly<Record<string, string>> = {
  hex: "Hexagon",
  o: "Surprised",
  spark: "Sparkle",
  specs: "Glasses",
  none: "No mouth",
  cat: "Cat",
};

export function mascotPartLabel(part: string): string {
  return labels[part] ?? part.charAt(0).toUpperCase() + part.slice(1);
}
