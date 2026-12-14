import { memo } from "react";

import type { ComposerCommandItem } from "~/features/composer/composer-command-items";
import { MentionMenuAvatar } from "~/features/composer/mention-menu-avatar";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import type { Appearance } from "~/lib/use-appearance";
import { cn } from "~/lib/utils";

export const ComposerCommandMenuItem = memo(function ComposerCommandMenuItem({
  optionId,
  item,
  appearance,
  isActive,
  onHighlight,
  onSelect,
}: {
  optionId: string;
  item: ComposerCommandItem;
  appearance: Appearance;
  isActive: boolean;
  onHighlight: (itemId: string) => void;
  onSelect: (item: ComposerCommandItem) => void;
}) {
  return (
    <div
      id={optionId}
      role="option"
      aria-selected={isActive}
      data-composer-item-id={item.id}
      data-slot="command-item"
      data-active={isActive || undefined}
      className={cn(
        "flex min-h-8 cursor-pointer select-none items-center gap-2 rounded-lg px-2 py-1.5 text-base outline-none data-disabled:pointer-events-none data-disabled:opacity-64 sm:min-h-7 sm:text-sm [&_svg:not([class*='text-'])]:text-muted-foreground",
        isActive && "bg-accent! text-accent-foreground!",
        isActive &&
          "forced-colors:bg-[Highlight]! forced-colors:text-[HighlightText]! forced-colors:forced-color-adjust-none forced-colors:[&_*]:text-[HighlightText]!",
      )}
      onMouseMove={() => {
        if (!isActive) onHighlight(item.id);
      }}
      onMouseDown={(event) => event.preventDefault()}
      onClick={() => onSelect(item)}
    >
      {item.type === "path" ? <FileEntryIcon path={item.path} appearance={appearance} /> : null}
      {item.type === "bot" ? <MentionMenuAvatar botId={item.botId} /> : null}
      <span className="flex min-w-0 flex-1 items-center gap-2">
        <span className="min-w-0 max-w-[45%] shrink-0 truncate font-sans text-xs font-medium">
          {item.label}
        </span>
        <span className="min-w-0 flex-1 truncate text-left text-secondary-label text-xs">
          {item.description}
        </span>
      </span>
    </div>
  );
});
