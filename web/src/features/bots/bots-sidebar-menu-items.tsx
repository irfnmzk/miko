import { ArrowLeftIcon, EyeIcon, PlusIcon } from "lucide-react";

import { MenuItem } from "~/components/ui/menu-item";
import { openCreateBotDialog } from "~/state/bot-dialogs-store";
import { showSidebarView } from "~/state/sidebar-view-store";

export function BotsSidebarMenuItems({
  hidden,
  hiddenCount,
}: {
  hidden: boolean;
  hiddenCount: number;
}) {
  if (hidden) {
    return (
      <MenuItem onClick={() => showSidebarView("bots")}>
        <ArrowLeftIcon />
        Back to bots
      </MenuItem>
    );
  }
  return (
    <>
      <MenuItem onClick={openCreateBotDialog}>
        <PlusIcon />
        New bot
      </MenuItem>
      <MenuItem disabled={hiddenCount === 0} onClick={() => showSidebarView("hidden-bots")}>
        <EyeIcon />
        <span className="min-w-0 flex-1">Show hidden bots</span>
        {hiddenCount > 0 ? (
          <span className="shrink-0 text-muted-foreground tabular-nums">{hiddenCount}</span>
        ) : null}
      </MenuItem>
    </>
  );
}
