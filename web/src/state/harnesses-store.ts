import { create } from "zustand";

import { describeError, listHarnesses } from "~/api/client";
import type { HarnessCatalog } from "~/api/types";

interface HarnessesState {
  catalogs: HarnessCatalog[];
  status: "idle" | "loading" | "loaded" | "failed";
  error: string | null;
}

export const useHarnessesStore = create<HarnessesState>(() => ({
  catalogs: [],
  status: "idle",
  error: null,
}));

export async function loadHarnesses() {
  if (useHarnessesStore.getState().status === "loading") return;
  useHarnessesStore.setState({ status: "loading" });
  try {
    useHarnessesStore.setState({ catalogs: await listHarnesses(), status: "loaded", error: null });
  } catch (error) {
    useHarnessesStore.setState({
      status: "failed",
      error: describeError(error, "Could not load the harnesses."),
    });
  }
}
