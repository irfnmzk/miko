import type { ReactNode } from "react";

import { SidebarProvider } from "~/components/ui/sidebar-provider";
import { AddProjectDialog } from "~/features/projects/add-project-dialog";
import { AppSidebar } from "~/features/sidebar/app-sidebar";
import { SidebarControl } from "~/features/sidebar/sidebar-control";
import { useWorkspaceConnection } from "~/features/sidebar/use-workspace-connection";

export function AppLayout({ children }: { children: ReactNode }) {
  useWorkspaceConnection();

  return (
    <SidebarProvider className="h-dvh! min-h-0!">
      <AppSidebar />
      {children}
      <SidebarControl />
      <AddProjectDialog />
    </SidebarProvider>
  );
}
