import { useEffect, useState } from "react";

import { describeError, retryDesktopServer } from "~/api/client";
import { otherWorkspaces, retryEveryMilliseconds } from "~/features/auth/unreachable-text";
import { sendTargetedWindowAction } from "~/features/desktop/desktop-bridge";
import { serverHost } from "~/features/sidebar/workspace-switcher-rows";
import { useDeviceStore } from "~/state/device-store";

export function useUnreachableScreen(server: string) {
  const device = useDeviceStore((state) => state.device);
  const [retrying, setRetrying] = useState(false);
  const [problem, setProblem] = useState("");

  useEffect(() => {
    const timer = window.setInterval(() => {
      void retryDesktopServer().catch(() => undefined);
    }, retryEveryMilliseconds);
    return () => window.clearInterval(timer);
  }, []);

  async function retry() {
    setRetrying(true);
    setProblem("");
    try {
      await retryDesktopServer();
    } catch (error) {
      setProblem(describeError(error, "Still can't reach it."));
    } finally {
      setRetrying(false);
    }
  }

  return {
    host: serverHost(server),
    retrying,
    problem,
    retry: () => void retry(),
    others: otherWorkspaces(device, server),
    open: (target: string) => sendTargetedWindowAction("switch", target),
  };
}
