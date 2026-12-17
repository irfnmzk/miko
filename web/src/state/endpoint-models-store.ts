import { create } from "zustand";

import { describeError, listEndpointModels } from "~/api/client";
import type { EndpointModel } from "~/api/types";

interface EndpointModelsState {
  models: EndpointModel[];
  status: "idle" | "loading" | "loaded" | "failed";
  error: string | null;
}

export const useEndpointModelsStore = create<EndpointModelsState>(() => ({
  models: [],
  status: "idle",
  error: null,
}));

export async function loadEndpointModels() {
  if (useEndpointModelsStore.getState().status === "loading") return;
  useEndpointModelsStore.setState({ status: "loading" });
  try {
    useEndpointModelsStore.setState({
      models: await listEndpointModels(),
      status: "loaded",
      error: null,
    });
  } catch (error) {
    useEndpointModelsStore.setState({
      status: "failed",
      error: describeError(error, "Could not load the models."),
    });
  }
}

export function refreshEndpointModelsIfLoaded() {
  if (useEndpointModelsStore.getState().status !== "idle") void loadEndpointModels();
}
