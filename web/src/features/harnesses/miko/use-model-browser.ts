import { useEffect, useState } from "react";

import { describeError, pinEndpointModel } from "~/api/client";
import type { EndpointModel } from "~/api/types";
import { addedModels, pageOf, searchModels } from "~/features/harnesses/miko/model-filter";
import { loadEndpointModels, useEndpointModelsStore } from "~/state/endpoint-models-store";

export function useModelBrowser() {
  const models = useEndpointModelsStore((state) => state.models);
  const status = useEndpointModelsStore((state) => state.status);
  const [query, setQuery] = useState("");
  const [requestedPage, setRequestedPage] = useState(1);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    void loadEndpointModels();
  }, []);

  async function setAdded(model: EndpointModel, added: boolean) {
    setBusyId(model.selectionId);
    setError(null);
    try {
      await pinEndpointModel(model.endpointId, model.modelId, added);
      await loadEndpointModels();
    } catch (caught) {
      setError(describeError(caught, "Could not change your models."));
    } finally {
      setBusyId(null);
    }
  }

  const page = pageOf(searchModels(models, query), requestedPage);
  return {
    loading: status !== "loaded" && models.length === 0,
    added: addedModels(models),
    query,
    search: (next: string) => {
      setQuery(next);
      setRequestedPage(1);
    },
    page,
    previous: () => setRequestedPage(page.page - 1),
    next: () => setRequestedPage(page.page + 1),
    busyId,
    add: (model: EndpointModel) => void setAdded(model, true),
    remove: (model: EndpointModel) => void setAdded(model, false),
    error,
  };
}
