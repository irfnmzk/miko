import { SidebarInset } from "~/components/ui/sidebar-inset";
import { useOpenFirstBot } from "~/features/bots/use-open-first-bot";
import { NoActiveSessionState } from "~/features/sidebar/no-active-session-state";
import { useIsMobile } from "~/lib/use-is-mobile";

export function HomeView() {
  const { opening } = useOpenFirstBot();
  const isMobile = useIsMobile();
  if (opening || isMobile) return <SidebarInset className="h-svh bg-background md:h-dvh" />;
  return <NoActiveSessionState />;
}
