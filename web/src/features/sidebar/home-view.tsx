import { SidebarInset } from "~/components/ui/sidebar-inset";
import { useOpenFirstBot } from "~/features/bots/use-open-first-bot";
import { NoActiveSessionState } from "~/features/sidebar/no-active-session-state";

export function HomeView() {
  const { opening } = useOpenFirstBot();
  if (opening) return <SidebarInset className="h-svh md:h-dvh" />;
  return <NoActiveSessionState />;
}
