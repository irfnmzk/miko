export const itemsPerScreen = 20;

export function screenCount(total: number): number {
  return Math.max(1, Math.ceil(total / itemsPerScreen));
}

export function itemsOnScreen<Entry>(items: readonly Entry[], screen: number): Entry[] {
  const start = screen * itemsPerScreen;
  return items.slice(start, start + itemsPerScreen);
}

export function screenRange(total: number, screen: number): string {
  if (total === 0) return "0";
  const first = screen * itemsPerScreen + 1;
  const last = Math.min(total, first + itemsPerScreen - 1);
  return `${first}–${last} of ${total}`;
}
