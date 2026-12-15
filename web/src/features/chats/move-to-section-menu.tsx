import { Menu } from "@base-ui/react/menu";
import { CheckIcon, FolderInputIcon } from "lucide-react";

import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { MenuSubmenuTrigger } from "~/components/ui/menu-submenu-trigger";
import { moveEntryToNewSection, moveEntryToSection } from "~/features/chats/chat-actions";
import type { ChatEntry } from "~/features/chats/chat-list";
import { useSectionsStore } from "~/state/sections-store";

function currentSectionId(entry: ChatEntry): string {
  return entry.kind === "bot" ? entry.bot.sectionId : entry.group.sectionId;
}

export function MoveToSectionMenu({ entry }: { entry: ChatEntry }) {
  const sections = useSectionsStore((state) => state.sections);
  const current = currentSectionId(entry);
  const inKnownSection = sections.some((section) => section.id === current);

  return (
    <Menu.SubmenuRoot>
      <MenuSubmenuTrigger>
        <FolderInputIcon />
        Move to section
      </MenuSubmenuTrigger>
      <MenuPopup side="inline-end" align="start" sideOffset={0}>
        {sections.map((section) => (
          <MenuItem key={section.id} onClick={() => moveEntryToSection(entry, section.id)}>
            <span className="min-w-0 flex-1 truncate">{section.name}</span>
            {section.id === current ? <CheckIcon /> : null}
          </MenuItem>
        ))}
        {sections.length > 0 ? <MenuSeparator /> : null}
        <MenuItem onClick={() => moveEntryToNewSection(entry)}>New section…</MenuItem>
        {inKnownSection ? (
          <MenuItem onClick={() => moveEntryToSection(entry, "")}>Remove from section</MenuItem>
        ) : null}
      </MenuPopup>
    </Menu.SubmenuRoot>
  );
}
