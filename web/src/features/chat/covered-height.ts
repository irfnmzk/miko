export const reservesSpaceSelector = "[data-composer-reserves-space]";

interface VerticalBounds {
  top: number;
  bottom: number;
}

export function coveredHeight(bounds: VerticalBounds, reservedTops: readonly number[]): number {
  const top = Math.min(bounds.top, ...reservedTops);
  return Math.round(bounds.bottom - top);
}

export function measureCoveredHeight(element: HTMLElement): number {
  const reserved = element.querySelectorAll<HTMLElement>(reservesSpaceSelector);
  const reservedTops = Array.from(reserved, (child) => child.getBoundingClientRect().top);
  return coveredHeight(element.getBoundingClientRect(), reservedTops);
}
