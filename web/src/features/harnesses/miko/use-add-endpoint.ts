import { type FormEvent, useEffect, useState } from "react";

import { addModelEndpoint, describeError, listModelProviders } from "~/api/client";
import type { ModelEndpoint, ModelProvider } from "~/api/types";
import {
  type EndpointForm,
  emptyForm,
  formFor,
  isEndpointFormComplete,
  withBaseUrl,
} from "~/features/harnesses/miko/endpoint-presets";

export function useAddEndpoint(onAdded: (endpoint: ModelEndpoint) => void) {
  const [providers, setProviders] = useState<ModelProvider[]>([]);
  const [form, setForm] = useState<EndpointForm>(emptyForm);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    listModelProviders()
      .then((listed) => {
        if (!current) return;
        setProviders(listed);
        if (listed[0]) setForm(formFor(listed[0]));
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, []);

  function change(next: Partial<EndpointForm>) {
    setForm((previous) => ({ ...previous, ...next }));
    setError(null);
  }

  function choose(choice: string) {
    const provider = providers.find((each) => each.id === choice);
    setForm(provider ? formFor(provider) : emptyForm);
    setError(null);
  }

  async function add() {
    setBusy(true);
    setError(null);
    try {
      onAdded(
        await addModelEndpoint({
          provider: form.provider,
          name: form.name.trim(),
          baseUrl: form.baseUrl.trim(),
          apiKey: form.apiKey.trim(),
        }),
      );
    } catch (caught) {
      setError(describeError(caught, "Could not add the endpoint."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (busy || !isEndpointFormComplete(form)) return;
    void add();
  }

  return {
    providers,
    chosen: providers.find((each) => each.id === form.choice) ?? null,
    detected: providers.find((each) => each.id === form.provider) ?? null,
    form,
    change,
    changeBaseUrl: (baseUrl: string) => {
      setForm((previous) => withBaseUrl(previous, baseUrl, providers));
      setError(null);
    },
    choose,
    complete: isEndpointFormComplete(form),
    busy,
    error,
    submit,
  };
}
