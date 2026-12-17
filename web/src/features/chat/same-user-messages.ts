import type { Item } from "~/api/types";
import { ItemMessage } from "~/api/types";

function userMessages(items: readonly Item[]): Item[] {
  return items.filter((item) => item.kind === ItemMessage && item.role === "user");
}

export function sameUserMessages(first: readonly Item[], second: readonly Item[]): boolean {
  if (first === second) return true;
  const firstUser = userMessages(first);
  const secondUser = userMessages(second);
  return (
    firstUser.length === secondUser.length &&
    firstUser.every((item, index) => item === secondUser[index])
  );
}
