import type { CSSProperties } from "react";

export function logoMaskStyle(logo: string): CSSProperties {
  const image = `url(/logos/${encodeURIComponent(logo)}.svg)`;
  return {
    maskImage: image,
    WebkitMaskImage: image,
    maskSize: "contain",
    WebkitMaskSize: "contain",
    maskRepeat: "no-repeat",
    WebkitMaskRepeat: "no-repeat",
    maskPosition: "center",
    WebkitMaskPosition: "center",
  };
}

export function logoInitial(name: string): string {
  const letter = name.replace(/^[^a-z0-9]+/i, "").charAt(0);
  return letter.toUpperCase() || "?";
}
