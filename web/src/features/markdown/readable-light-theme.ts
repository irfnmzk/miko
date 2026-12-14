import { getResolvedOrResolveTheme, registerCustomTheme, type DiffsTheme } from "@pierre/diffs";

export const readableLightThemeName = "readable-light";

const minimumContrast = 4.5;
const furtherMinimumContrast = 6;
const darkestSurfaceLuminance = 0.69;
const furtherDarkenedColors = new Set(["#1ca1c7", "#636363", "#1a85d4"]);

type Rgb = [number, number, number];
type ZedTheme = NonNullable<DiffsTheme["zed"]>;

function channelLuminance(channel: number): number {
  const value = channel / 255;
  return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
}

function contrastOnLightCode([red, green, blue]: Rgb): number {
  const luminance =
    0.2126 * channelLuminance(red) +
    0.7152 * channelLuminance(green) +
    0.0722 * channelLuminance(blue);
  return (darkestSurfaceLuminance + 0.05) / (luminance + 0.05);
}

function darken([red, green, blue]: Rgb): Rgb {
  return [Math.floor(red * 0.96), Math.floor(green * 0.96), Math.floor(blue * 0.96)];
}

function toHex(rgb: Rgb): string {
  return rgb.map((channel) => channel.toString(16).padStart(2, "0")).join("");
}

export function readableOnLightCode(color: string, contrast = minimumContrast): string {
  const match = /^#([0-9a-f]{6})([0-9a-f]{2})?$/i.exec(color);
  const hex = match?.[1];
  if (match === null || hex === undefined) return color;
  let rgb: Rgb = [
    Number.parseInt(hex.slice(0, 2), 16),
    Number.parseInt(hex.slice(2, 4), 16),
    Number.parseInt(hex.slice(4, 6), 16),
  ];
  if (contrastOnLightCode(rgb) >= contrast) return color;
  while (contrastOnLightCode(rgb) < contrast) rgb = darken(rgb);
  return `#${toHex(rgb)}${match[2] ?? ""}`;
}

function readableSyntaxColor(color: string): string {
  const further = furtherDarkenedColors.has(color.toLowerCase());
  return readableOnLightCode(color, further ? furtherMinimumContrast : minimumContrast);
}

function withReadableSyntax(theme: ZedTheme): ZedTheme {
  const syntax = Object.fromEntries(
    Object.entries(theme.style.syntax ?? {}).map(([scope, style]) => {
      if (typeof style === "string") return [scope, readableSyntaxColor(style)];
      if (!style.color) return [scope, style];
      return [scope, { ...style, color: readableSyntaxColor(style.color) }];
    }),
  );
  return { ...theme, name: readableLightThemeName, style: { ...theme.style, syntax } };
}

registerCustomTheme(
  readableLightThemeName,
  async () => {
    const base = await getResolvedOrResolveTheme("pierre-light", "highlights");
    if (!base.zed) throw new Error("pierre-light has no Highlights palette");
    return withReadableSyntax(base.zed);
  },
  "zed",
);
