const freshFor = 20_000;

export function isFreshMessage(updatedAt: string, now: number): boolean {
  const at = Date.parse(updatedAt);
  return !Number.isNaN(at) && now - at < freshFor;
}
