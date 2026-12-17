import { create } from "zustand";

import type { Setup } from "~/api/types";

interface SetupState {
  setup: Setup | null;
}

export const useSetupStore = create<SetupState>(() => ({
  setup: null,
}));

export function replaceSetup(setup: Setup) {
  useSetupStore.setState({ setup });
}

export function isAgentReady(setup: Setup): boolean {
  return setup.agent.installed && setup.agent.signedIn;
}
