import { LoadingState } from "~/components/ui/loading-state";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { Empty } from "~/components/ui/empty";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyHeader } from "~/components/ui/empty-header";
import { EmptyTitle } from "~/components/ui/empty-title";

export function GroupMissingState({ loading }: { loading: boolean }) {
  return (
    <SidebarInset className="h-dvh min-h-0 overflow-hidden">
      {loading ? (
        <LoadingState label="Loading group" />
      ) : (
        <Empty className="flex-1">
          <EmptyHeader>
            <EmptyTitle>Group not found</EmptyTitle>
            <EmptyDescription>It may have been deleted. Pick another chat.</EmptyDescription>
          </EmptyHeader>
        </Empty>
      )}
    </SidebarInset>
  );
}
