import { allTags } from "~/features/chats/chat-list";
import { cn } from "~/lib/utils";

function TagTab({
  label,
  active,
  onSelect,
}: {
  label: string;
  active: boolean;
  onSelect: () => void;
}) {
  return (
    <button
      type="button"
      aria-pressed={active}
      onClick={onSelect}
      className={cn(
        "h-7 shrink-0 cursor-pointer rounded-md px-2.5 text-xs font-medium outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring max-md:h-8 max-md:text-sm",
        active
          ? "bg-sidebar-row-active text-sidebar-foreground"
          : "text-sidebar-muted-foreground hover:bg-sidebar-row-hover hover:text-sidebar-foreground",
      )}
    >
      {label}
    </button>
  );
}

export function TagTabs({
  tags,
  selected,
  onSelect,
}: {
  tags: string[];
  selected: string;
  onSelect: (tag: string) => void;
}) {
  if (tags.length === 0) return null;
  return (
    <div
      role="group"
      aria-label="Filter by tag"
      className="flex gap-0.5 overflow-x-auto px-0.5 pt-1 [scrollbar-width:none]"
    >
      <TagTab label="All" active={selected === allTags} onSelect={() => onSelect(allTags)} />
      {tags.map((tag) => (
        <TagTab
          key={tag}
          label={tag}
          active={selected.toLowerCase() === tag.toLowerCase()}
          onSelect={() => onSelect(tag)}
        />
      ))}
    </div>
  );
}
