import type { Bot } from "~/api/types";
import { deriveProjectIdentity, type ProjectIconColor } from "~/lib/project-identity";

export const botPictureShapes = ["circle", "rounded", "hexagon"] as const;

export type BotPictureShape = (typeof botPictureShapes)[number];

export const botPictureColors = [
  "blue",
  "violet",
  "pink",
  "red",
  "orange",
  "amber",
  "green",
  "teal",
] as const satisfies readonly ProjectIconColor[];

export type BotPictureColor = (typeof botPictureColors)[number];

const shapeLabels: Readonly<Record<BotPictureShape, string>> = {
  circle: "Circle",
  rounded: "Rounded square",
  hexagon: "Hexagon",
};

const word = /[\p{L}\p{N}]+/gu;

function firstGlyph(text: string): string {
  return Array.from(text)[0]?.toUpperCase() ?? "";
}

export function botInitials(name: string): string {
  const words = name.normalize("NFKC").match(word) ?? [];
  const first = words[0];
  if (first === undefined) return "?";
  const second = words[1];
  if (second === undefined) return firstGlyph(first);
  return `${firstGlyph(first)}${firstGlyph(second)}`;
}

function isShape(value: string): value is BotPictureShape {
  return botPictureShapes.some((shape) => shape === value);
}

function isColor(value: string): value is BotPictureColor {
  return botPictureColors.some((color) => color === value);
}

export function botPictureShape(value: string): BotPictureShape {
  return isShape(value) ? value : "circle";
}

export function botPictureColor(bot: Pick<Bot, "name" | "pictureColor">): ProjectIconColor {
  if (isColor(bot.pictureColor)) return bot.pictureColor;
  return deriveProjectIdentity(bot.name).color;
}

export function botPictureShapeLabel(shape: BotPictureShape): string {
  return shapeLabels[shape];
}
