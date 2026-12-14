import { PlusIcon } from "lucide-react";

import { GroupRow } from "~/features/groups/group-row";
import { useSidebarGroups } from "~/features/groups/use-sidebar-groups";
import { openCreateGroupDialog } from "~/state/group-dialogs-store";

export function GroupList({ query }: { query: string }) {
  const rows = useSidebarGroups(query);

  return (
    <div className="flex flex-col gap-0.5 pt-3">
      <div className="flex h-8 items-center justify-between px-2">
        <span className="text-xs font-medium text-sidebar-muted-foreground">Groups</span>
        <button
          type="button"
          aria-label="New group"
          onClick={openCreateGroupDialog}
          className="flex size-6 cursor-pointer max-md:hidden items-center justify-center rounded-md text-sidebar-muted-foreground hover:bg-sidebar-row-hover hover:text-sidebar-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <PlusIcon className="size-3.5" />
        </button>
      </div>
      <ul role="presentation" className="relative flex flex-col gap-0.5">
        {rows.map((row) => (
          <GroupRow
            key={row.group.id}
            group={row.group}
            members={row.members}
            preview={row.preview}
            isActive={row.isActive}
            busy={row.busy}
          />
        ))}
      </ul>
    </div>
  );
}
