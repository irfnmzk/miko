import { useEffect, useRef, useState } from "react";

import { describeError } from "~/api/client";
import type { Connection, ConnectResponse } from "~/api/types";
import {
  finishedAtOnce,
  openSignInTab,
  sendTabTo,
  waitForSignIn,
} from "~/features/connections/sign-in-flow";

export type SignInPhase = "idle" | "working" | "waiting";

export function useSignIn() {
  const [phase, setPhase] = useState<SignInPhase>("idle");
  const [error, setError] = useState<string | null>(null);
  const cancelled = useRef(false);

  useEffect(() => {
    cancelled.current = false;
    return () => {
      cancelled.current = true;
    };
  }, []);

  async function run(
    start: () => Promise<ConnectResponse>,
    opensTab: boolean,
  ): Promise<Connection | null> {
    setError(null);
    setPhase("working");
    const tab = opensTab ? openSignInTab() : null;
    try {
      const response = await start();
      if (finishedAtOnce(response)) {
        tab?.close();
        return response.connection ?? null;
      }
      sendTabTo(tab, response.authorizeUrl ?? "");
      setPhase("waiting");
      return await waitForSignIn(response.signInId ?? "", () => cancelled.current);
    } catch (caught) {
      tab?.close();
      setError(describeError(caught, "Could not connect."));
      return null;
    } finally {
      if (!cancelled.current) setPhase("idle");
    }
  }

  return { phase, error, busy: phase !== "idle", run };
}
