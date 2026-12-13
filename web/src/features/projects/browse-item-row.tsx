import { CornerLeftUpIcon, FolderGit2Icon, FolderIcon } from "lucide-react";

import { CommandItem } from "~/components/ui/command-item";
import { PickerRowContent } from "~/components/ui/picker-row-content";
import type { BrowseItem } from "~/features/projects/use-add-project-dialog";

const itemIconClassName = "size-4 text-icon-muted";

function BrowseItemIcon({ item }: { item: BrowseItem }) {
  if (item.kind === "up") return <CornerLeftUpIcon className={itemIconClassName} />;
  if (item.folder.isRepository) return <FolderGit2Icon className={itemIconClassName} />;
  return <FolderIcon className={itemIconClassName} />;
}

export function BrowseItemRow({
  item,
  highlighted,
  onHighlight,
  onSelect,
}: {
  item: BrowseItem;
  highlighted: boolean;
  onHighlight: () => void;
  onSelect: () => void;
}) {
  const title = item.kind === "up" ? ".." : item.folder.name;
  return (
    <CommandItem
      highlighted={highlighted}
      onMouseMove={onHighlight}
      onMouseDown={(event) => event.preventDefault()}
      onClick={onSelect}
      className="cursor-pointer"
    >
      <PickerRowContent
        icon={<BrowseItemIcon item={item} />}
        title={<span className="truncate">{title}</span>}
      />
      {item.kind === "folder" && item.folder.isRepository ? (
        <span className="ms-auto shrink-0 text-muted-foreground/85 text-xs">git</span>
      ) : null}
    </CommandItem>
  );
}
