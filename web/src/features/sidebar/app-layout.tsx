import type { ReactNode } from "react";

import { SidebarProvider } from "~/components/ui/sidebar-provider";
import { DeleteBotDialog } from "~/features/bots/delete-bot-dialog";
import { BotSettingsDialog } from "~/features/bots/bot-settings-dialog";
import { RenameBotDialog } from "~/features/bots/rename-bot-dialog";
import { DeleteGroupDialog } from "~/features/groups/delete-group-dialog";
import { LeaveGroupDialog } from "~/features/groups/leave-group-dialog";
import { RenameGroupDialog } from "~/features/groups/rename-group-dialog";
import { useFirstBot } from "~/features/bots/use-first-bot";
import { useNewBotShortcut } from "~/features/bots/use-new-bot-shortcut";
import { useNewBotStarter } from "~/features/bots/use-new-bot-starter";
import { PageDialog } from "~/features/pages/page-dialog";
import { SettingsModal } from "~/features/settings/settings-modal";
import { SetupGate } from "~/features/setup/setup-gate";
import { AppSidebar } from "~/features/sidebar/app-sidebar";
import { SidebarControl } from "~/features/sidebar/sidebar-control";
import { useWorkspaceConnection } from "~/features/sidebar/use-workspace-connection";
import { useVisualViewport } from "~/lib/use-visual-viewport";

export function AppLayout({ children }: { children: ReactNode }) {
  useWorkspaceConnection();
  useVisualViewport();
  useNewBotShortcut();
  useNewBotStarter();
  useFirstBot();

  return (
    <SidebarProvider className="h-dvh! min-h-0!">
      <AppSidebar />
      {children}
      <SidebarControl />
      <RenameGroupDialog />
      <DeleteGroupDialog />
      <LeaveGroupDialog />
      <RenameBotDialog />
      <DeleteBotDialog />
      <BotSettingsDialog />
      <PageDialog />
      <SetupGate />
      <SettingsModal />
    </SidebarProvider>
  );
}
