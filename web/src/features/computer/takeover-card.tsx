import type { Item } from "~/api/types";
import { PendingTakeoverCard } from "~/features/computer/pending-takeover-card";
import { isPendingTakeover } from "~/features/computer/pending-takeover";
import { SettledTakeoverRow } from "~/features/computer/settled-takeover-row";

export function TakeoverCard({ item }: { item: Item }) {
  if (isPendingTakeover(item)) return <PendingTakeoverCard request={item} />;
  return <SettledTakeoverRow request={item} />;
}
