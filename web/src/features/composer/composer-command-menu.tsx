import { useLayoutEffect, useRef } from "react";

import { ScrollArea } from "~/components/ui/scroll-area";
import { ComposerBannerSurface } from "~/features/composer/composer-banner-surface";
import {
  type ComposerCommandItem,
  composerSuggestionOptionId,
} from "~/features/composer/composer-command-items";
import { ComposerCommandMenuItem } from "~/features/composer/composer-command-menu-item";
import type { ComposerTriggerKind } from "~/features/composer/composer-trigger";
import { useAppearance } from "~/lib/use-appearance";

const listLabels: Record<ComposerTriggerKind, string> = {
  path: "Files and folders",
  "slash-command": "Commands",
};

function emptyText(kind: ComposerTriggerKind, loading: boolean): string {
  if (loading) return "Searching workspace files...";
  return kind === "path" ? "No matching files or folders." : "No matching command.";
}

export function ComposerCommandMenu({
  listId,
  kind,
  items,
  activeItemId,
  loading,
  onHighlight,
  onSelect,
}: {
  listId: string;
  kind: ComposerTriggerKind;
  items: readonly ComposerCommandItem[];
  activeItemId: string | null;
  loading: boolean;
  onHighlight: (itemId: string) => void;
  onSelect: (item: ComposerCommandItem) => void;
}) {
  const appearance = useAppearance();
  const listRef = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    if (activeItemId === null) return;
    listRef.current
      ?.querySelector<HTMLElement>(`[data-composer-item-id="${CSS.escape(activeItemId)}"]`)
      ?.scrollIntoView({ block: "nearest" });
  }, [activeItemId]);

  return (
    <ComposerBannerSurface
      ref={listRef}
      className="flex min-h-0 w-full flex-col overflow-hidden pb-(--chat-composer-attachment-overlap) **:data-[slot=scroll-area-scrollbar]:data-[orientation=vertical]:my-4"
      data-composer-command-drawer="true"
    >
      {items.length > 0 ? (
        <ScrollArea className="flex max-h-72 flex-col" scrollFade>
          <div
            id={listId}
            role="listbox"
            aria-label={listLabels[kind]}
            className="min-h-0 scroll-pb-6 not-empty:scroll-py-2 not-empty:p-2"
            data-slot="command-list"
          >
            <div data-slot="command-group">
              {items.map((item) => (
                <ComposerCommandMenuItem
                  key={item.id}
                  optionId={composerSuggestionOptionId(listId, item.id)}
                  item={item}
                  appearance={appearance}
                  isActive={item.id === activeItemId}
                  onHighlight={onHighlight}
                  onSelect={onSelect}
                />
              ))}
            </div>
          </div>
        </ScrollArea>
      ) : (
        <div className="px-5 pt-3.5 pb-7">
          <p className="text-secondary-label text-xs">{emptyText(kind, loading)}</p>
        </div>
      )}
    </ComposerBannerSurface>
  );
}
