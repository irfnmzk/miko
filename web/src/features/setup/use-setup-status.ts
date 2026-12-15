import { useEffect } from "react";

import { getSetup } from "~/api/client";
import type { Setup } from "~/api/types";
import { loadHarnesses } from "~/state/harnesses-store";
import { isAgentReady, replaceSetup, useSetupStore } from "~/state/setup-store";

const waitingInterval = 4000;
const settledInterval = 60000;

function nextCheckIn(setup: Setup | null): number {
  if (setup === null) return waitingInterval;
  return isAgentReady(setup) ? settledInterval : waitingInterval;
}

export async function checkSetup() {
  const before = useSetupStore.getState().setup;
  const after = await getSetup();
  replaceSetup(after);
  const becameReady = before !== null && !isAgentReady(before) && isAgentReady(after);
  if (becameReady) await loadHarnesses();
}

export function useSetupStatus() {
  const setup = useSetupStore((state) => state.setup);

  useEffect(() => {
    let timer = 0;
    let current = true;
    async function check() {
      await checkSetup().catch(() => undefined);
      if (!current) return;
      timer = window.setTimeout(() => void check(), nextCheckIn(useSetupStore.getState().setup));
    }
    void check();
    const onFocus = () => void checkSetup().catch(() => undefined);
    window.addEventListener("focus", onFocus);
    return () => {
      current = false;
      window.clearTimeout(timer);
      window.removeEventListener("focus", onFocus);
    };
  }, []);

  return setup;
}
