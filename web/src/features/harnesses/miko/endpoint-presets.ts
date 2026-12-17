import type { ModelProvider } from "~/api/types";

export interface EndpointForm {
  choice: string;
  provider: string;
  name: string;
  baseUrl: string;
  apiKey: string;
}

export const otherChoice = "other";

export const emptyForm: EndpointForm = {
  choice: otherChoice,
  provider: "",
  name: "",
  baseUrl: "",
  apiKey: "",
};

export function formFor(provider: ModelProvider): EndpointForm {
  return {
    choice: provider.id,
    provider: provider.id,
    name: provider.name,
    baseUrl: provider.baseUrl,
    apiKey: "",
  };
}

function hostOf(baseUrl: string): string {
  try {
    const host = new URL(baseUrl.trim()).hostname.toLowerCase();
    return host === "127.0.0.1" ? "localhost" : host;
  } catch {
    return "";
  }
}

export function detectProvider(
  providers: readonly ModelProvider[],
  baseUrl: string,
): ModelProvider | null {
  const host = hostOf(baseUrl);
  if (host === "") return null;
  return providers.find((provider) => hostOf(provider.baseUrl) === host) ?? null;
}

export function withBaseUrl(
  form: EndpointForm,
  baseUrl: string,
  providers: readonly ModelProvider[],
): EndpointForm {
  const before = detectProvider(providers, form.baseUrl);
  const detected = detectProvider(providers, baseUrl);
  const nameWasGuessed = form.name === "" || form.name === before?.name;
  return {
    ...form,
    baseUrl,
    provider: detected?.id ?? "",
    name: nameWasGuessed ? (detected?.name ?? "") : form.name,
  };
}

export function isLocalEndpoint(baseUrl: string): boolean {
  return hostOf(baseUrl) === "localhost";
}

export function isEndpointFormComplete(form: EndpointForm): boolean {
  return form.name.trim() !== "" && form.baseUrl.trim() !== "";
}
