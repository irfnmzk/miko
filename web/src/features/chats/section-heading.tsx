import { ContextMenu } from "@base-ui/react/context-menu";
import { PencilIcon, Trash2Icon } from "lucide-react";

import type { Section } from "~/api/types";
import { ContextMenuPopup } from "~/components/ui/context-menu-popup";
import { MenuItem } from "~/components/ui/menu-item";
import { deleteSidebarSection } from "~/features/chats/chat-actions";
import { SectionNameInput } from "~/features/chats/section-name-input";
import {
  startRenamingSection,
  toggleSectionCollapsed,
  useSidebarSectionsStore,
} from "~/state/sidebar-sections-store";

export function SectionHeading({ section, open }: { section: Section; open: boolean }) {
  const renaming = useSidebarSectionsStore((state) => state.renamingSectionId === section.id);
  if (renaming) {
    return (
      <div className="px-0.5 pt-3">
        <SectionNameInput section={section} />
      </div>
    );
  }
  return (
    <ContextMenu.Root>
      <ContextMenu.Trigger
        render={
          <button
            type="button"
            aria-expanded={open}
            onClick={() => toggleSectionCollapsed(section.id)}
            className="group/section-heading flex h-8 w-full cursor-pointer items-center rounded-md px-2 pt-3 text-left text-xs font-medium text-sidebar-muted-foreground outline-none hover:text-sidebar-foreground focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring max-md:text-sm"
          />
        }
      >
        <span className="min-w-0 flex-1 truncate">{section.name}</span>
        <span className="shrink-0 font-normal opacity-0 group-hover/section-heading:opacity-70">
          {open ? "Hide" : "Show"}
        </span>
      </ContextMenu.Trigger>
      <ContextMenuPopup>
        <MenuItem onClick={() => startRenamingSection(section.id)}>
          <PencilIcon />
          Rename
        </MenuItem>
        <MenuItem variant="destructive" onClick={() => deleteSidebarSection(section.id)}>
          <Trash2Icon />
          Delete section
        </MenuItem>
      </ContextMenuPopup>
    </ContextMenu.Root>
  );
}
