import { useState } from "react";

import type { Section } from "~/api/types";
import { renameSidebarSection } from "~/features/chats/chat-actions";
import { stopRenamingSection } from "~/state/sidebar-sections-store";

export function SectionNameInput({ section }: { section: Section }) {
  const [draft, setDraft] = useState(section.name);

  function commit() {
    const next = draft.trim();
    if (next !== "" && next !== section.name) renameSidebarSection(section.id, next);
    stopRenamingSection();
  }

  return (
    <input
      autoFocus
      aria-label="Section name"
      maxLength={40}
      value={draft}
      onFocus={(event) => event.currentTarget.select()}
      onChange={(event) => setDraft(event.currentTarget.value)}
      onBlur={commit}
      onKeyDown={(event) => {
        if (event.key === "Enter") event.currentTarget.blur();
        if (event.key === "Escape") {
          setDraft(section.name);
          stopRenamingSection();
        }
      }}
      className="h-7 w-full rounded-md bg-sidebar-row-hover px-2 text-xs font-medium text-sidebar-foreground outline-none ring-1 ring-inset ring-ring/70 max-md:text-base"
    />
  );
}
