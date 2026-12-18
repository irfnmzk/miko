import { useState } from "react";

import { describeError, registerPC } from "~/api/client";
import { pcName } from "~/features/computers/pc-name";
import { isDesktopWindow, sendTargetedWindowAction } from "~/features/desktop/desktop-bridge";
import { servesThisServer, useDeviceStore } from "~/state/device-store";
import { useHosting } from "~/state/me-store";

export function useRegisterPC() {
  const registered = useDeviceStore((state) => servesThisServer(state.device));
  const allowed = useHosting().registerPc && isDesktopWindow() && !registered;
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function register() {
    setBusy(true);
    setError(null);
    try {
      const joined = await registerPC(pcName(navigator.userAgent));
      sendTargetedWindowAction("register-pc", joined.joinToken);
    } catch (caught) {
      setError(describeError(caught, "Could not register this PC."));
    } finally {
      setBusy(false);
    }
  }

  return { allowed, busy, error, register: () => void register() };
}
