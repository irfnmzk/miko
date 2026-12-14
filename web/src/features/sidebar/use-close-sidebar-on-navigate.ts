import { useRouterState } from "@tanstack/react-router";
import { useEffect } from "react";

import { useSidebar } from "~/components/ui/sidebar-context";

export function useCloseSidebarOnNavigate() {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const { setOpenMobile } = useSidebar();

  useEffect(() => {
    setOpenMobile(pathname === "/");
  }, [pathname, setOpenMobile]);
}
