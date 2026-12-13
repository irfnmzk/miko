import type { Item } from "~/api/types";
import { ItemThought } from "~/api/types";
import { ThoughtRow } from "~/features/chat/thought-row";
import { ToolCallRow } from "~/features/chat/tool-call-row";

export function WorkEntryRow({ entry, active }: { entry: Item; active: boolean }) {
  if (entry.kind === ItemThought) return <ThoughtRow entry={entry} active={active} />;
  return <ToolCallRow entry={entry} active={active} />;
}
