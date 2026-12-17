import { useEffect, useState } from "react";

import {
  describeError,
  listModelEndpoints,
  refreshModelEndpoint,
  removeModelEndpoint,
} from "~/api/client";
import type { ModelEndpoint } from "~/api/types";
import { useHarnessesStore } from "~/state/harnesses-store";

export function useModelEndpoints() {
  const [endpoints, setEndpoints] = useState<ModelEndpoint[] | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    function load() {
      listModelEndpoints()
        .then((listed) => {
          if (current) setEndpoints(listed);
        })
        .catch((caught: unknown) => {
          if (current) setError(describeError(caught, "Could not load the endpoints."));
        });
    }
    load();
    const stopWatching = useHarnessesStore.subscribe(load);
    return () => {
      current = false;
      stopWatching();
    };
  }, []);

  async function act(endpointId: string, action: () => Promise<unknown>, failure: string) {
    setBusyId(endpointId);
    setError(null);
    try {
      await action();
      setEndpoints(await listModelEndpoints());
    } catch (caught) {
      setError(describeError(caught, failure));
    } finally {
      setBusyId(null);
    }
  }

  return {
    endpoints,
    busyId,
    error,
    refresh: (endpointId: string) =>
      void act(endpointId, () => refreshModelEndpoint(endpointId), "Could not refresh the models."),
    remove: (endpointId: string) =>
      void act(endpointId, () => removeModelEndpoint(endpointId), "Could not remove the endpoint."),
  };
}
