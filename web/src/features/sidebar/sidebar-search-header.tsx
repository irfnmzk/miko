import { FolderPlusIcon, SearchIcon, SquarePenIcon, XIcon } from "lucide-react";
import type { KeyboardEvent } from "react";

import { Button } from "~/components/ui/button";
import { SidebarHeaderIconButton } from "~/features/sidebar/sidebar-header-icon-button";

interface SidebarSearchHeaderProps {
  query: string;
  onQueryChange: (query: string) => void;
  onAddProject: () => void;
  onNewSession: () => void;
}

export function SidebarSearchHeader({
  query,
  onQueryChange,
  onAddProject,
  onNewSession,
}: SidebarSearchHeaderProps) {
  const isSearching = query.length > 0;

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key !== "Escape" || !isSearching) return;
    event.preventDefault();
    onQueryChange("");
  }

  return (
    <div className="isolate flex items-center gap-1">
      <div className="flex h-8 min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-1.5 text-sm font-medium text-sidebar-muted-foreground hover:bg-sidebar-row-hover hover:text-sidebar-foreground focus-within:bg-sidebar-row-hover focus-within:text-sidebar-foreground focus-within:ring-1 focus-within:ring-inset focus-within:ring-ring/70">
        <SearchIcon className="size-4 shrink-0 text-(--sidebar-icon-color)" />
        <span className="min-w-0 flex-1" data-slot="input-control" data-size="default">
          <input
            type="search"
            data-slot="input"
            value={query}
            onChange={(event) => onQueryChange(event.currentTarget.value)}
            onKeyDown={handleKeyDown}
            placeholder="Search"
            aria-label="Search sessions"
            className="h-auto w-full min-w-0 rounded-[inherit] p-0 text-sm font-medium leading-normal text-sidebar-foreground outline-none placeholder:text-sidebar-muted-foreground [transition:background-color_5000000s_ease-in-out_0s] [&::-webkit-search-cancel-button]:appearance-none [&::-webkit-search-decoration]:appearance-none [&::-webkit-search-results-button]:appearance-none [&::-webkit-search-results-decoration]:appearance-none"
          />
        </span>
        {isSearching ? (
          <Button
            type="button"
            size="icon-micro"
            variant="ghost-muted"
            className="shrink-0"
            aria-label="Clear session search"
            onClick={() => onQueryChange("")}
          >
            <XIcon className="size-3" />
          </Button>
        ) : null}
      </div>
      <div className="flex shrink-0 items-center">
        <SidebarHeaderIconButton label="Add project" onClick={onAddProject}>
          <FolderPlusIcon />
        </SidebarHeaderIconButton>
        <SidebarHeaderIconButton label="New session" onClick={onNewSession}>
          <SquarePenIcon />
        </SidebarHeaderIconButton>
      </div>
    </div>
  );
}
