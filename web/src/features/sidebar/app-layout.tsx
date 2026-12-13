import type { ReactNode } from "react";

import { SidebarProvider } from "~/components/ui/sidebar-provider";
import { CreateBotDialog } from "~/features/bots/create-bot-dialog";
import { DeleteBotDialog } from "~/features/bots/delete-bot-dialog";
import { RenameBotDialog } from "~/features/bots/rename-bot-dialog";
import { useNewBotShortcut } from "~/features/bots/use-new-bot-shortcut";
import { PageDialog } from "~/features/pages/page-dialog";
import { AddProjectDialog } from "~/features/projects/add-project-dialog";
import { AppSidebar } from "~/features/sidebar/app-sidebar";
import { SidebarControl } from "~/features/sidebar/sidebar-control";
import { useWorkspaceConnection } from "~/features/sidebar/use-workspace-connection";

export function AppLayout({ children }: { children: ReactNode }) {
  useWorkspaceConnection();
  useNewBotShortcut();

  return (
    <SidebarProvider className="h-dvh! min-h-0!">
      <AppSidebar />
      {children}
      <SidebarControl />
      <AddProjectDialog />
      <CreateBotDialog />
      <RenameBotDialog />
      <DeleteBotDialog />
      <PageDialog />
    </SidebarProvider>
  );
}
